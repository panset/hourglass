// SPDX-License-Identifier: MIT
// What the dialogs that ask automation for something share (Deploy, Change, Undeploy): When, the send button, and every
// outcome of a submit (UX 3.5, 3.6 and 4). Nothing here keeps an answer: the body passes through `send` to the request.
import { useEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { ApiError } from "../../api/client";
import { Alert, Button, Modal, SendFooter, useToast, whenOf, whenProblem, type AlertTone, type DeploymentFormState, type When } from "../../components";
import {
  acceptedText,
  deadEnd,
  lostText,
  refusalLines,
  submitDeployment,
  unavailableText,
  type DeploymentRequestCreate,
  type RowRequest,
  type SubmitContext,
} from "./deploymentApi";
import styles from "./setups.module.css";

/** What a dialog was opened for. A copy, so that a refresh of the list never changes an open dialog. */
export interface RequestTarget {
  setupId: number;
  setup: string;
  holdId: number;
  /** Opened by "Acquire and deploy". */
  justAcquired?: boolean;
  /** The person the setup is offered to. */
  offeredTo?: string;
  /** The hold's latest request. */
  last?: RowRequest | null;
  /** `last` is scheduled, and the new request replaces it. */
  change?: boolean;
}

export interface RequestDialogProps {
  target: RequestTarget;
  /** Closed without a request. */
  onClose: () => void;
  /** Automation accepted, and the request is stored. */
  onDone: () => void;
  /** After every outcome of a submit: the list behind the dialog is read again. */
  reload: () => void;
  fallbackFocus?: RefObject<HTMLElement>;
}

export interface Banner {
  tone: AlertTone;
  lines: string[];
}

export const asApiError = (e: unknown) => (e instanceof ApiError ? e : new ApiError(0, "unknown", "The request could not be sent."));

export type RequestDialogState = ReturnType<typeof useRequestDialog>;

/** The state of one such dialog. `form` and `loadForm` are a deployment's; an undeploy has no form. */
export function useRequestDialog(
  action: RowRequest["action"],
  { target, onDone, reload }: RequestDialogProps,
  { form, loadForm, notice: first }: { form?: DeploymentFormState; loadForm?: () => Promise<void>; notice?: Banner } = {},
) {
  const { setup, justAcquired = false, change = false } = target;
  const toast = useToast();
  const [when, setWhenOnly] = useState<When>(() => whenOf((change && target.last?.run_at) || null));
  const [timeError, setTimeError] = useState<string>();
  const [sending, setSending] = useState(false);
  const [dead, setDead] = useState<string>();
  /** What the dialog opens with; the first outcome of a submit takes its place. */
  const [notice, setNotice] = useState<Banner | undefined>(first);
  const [banner, setBanner] = useState<Banner>();
  // Where the focus goes once the controls are enabled again. Fields take it by themselves (`DeploymentFields`).
  const [focus, setFocus] = useState<{ on: "banner" | "time" }>();
  // The server may have stored the request although no answer came: closing must not say otherwise.
  const unsure = useRef(false);
  const bannerRef = useRef<HTMLDivElement>(null);
  const bodyRef = useRef<HTMLDivElement>(null);
  const closeRef = useRef<HTMLSpanElement>(null);
  const context: SubmitContext = { setup, action, change, later: when.later, justAcquired };

  useEffect(() => {
    if (banner) bannerRef.current?.scrollIntoView?.({ block: "nearest" });
  }, [banner]);
  useEffect(() => {
    if (!focus || sending) return;
    if (focus.on === "banner") bannerRef.current?.focus();
    else bodyRef.current?.querySelector<HTMLElement>('input[type="datetime-local"]')?.focus();
  }, [focus, sending]);
  useEffect(() => {
    if (dead) closeRef.current?.querySelector("button")?.focus();
  }, [dead]);

  const show = (next: Banner, focusIt: boolean) => {
    setBanner(next);
    if (focusIt) setFocus({ on: "banner" });
  };

  /** Checks in the browser. True when the request can be sent. */
  const check = (): boolean => {
    const time = whenProblem(when);
    const problem = form?.check(time ? 1 : 0);
    setTimeError(time);
    if (time && problem === undefined) setFocus({ on: "time" });
    setBanner(problem ? { tone: "error", lines: [problem] } : undefined);
    return problem === undefined && !time;
  };

  /** Puts messages at their fields; without a form there is none to put them at. */
  const refuse = (messages: Readonly<Record<string, string>>) => form?.refuse(messages) ?? { rest: Object.values(messages), focused: false };

  const refused = async (e: ApiError) => {
    unsure.current = e.status === 0 || e.status >= 500;
    const end = deadEnd(e, context);
    if (end) {
      setDead(end);
    } else if (e.code === "deployment_refused") {
      const { rest, focused } = refuse(e.details?.fields ?? {});
      show({ tone: "error", lines: refusalLines(e, context, form?.shown ?? [], rest) }, !focused);
    } else if (e.code === "automation_unavailable") {
      show({ tone: "error", lines: [unavailableText(context)] }, true);
    } else if (e.code === "form_changed" && loadForm) {
      await loadForm();
      show({ tone: "warning", lines: ["The form has changed. Check your answers, then send the request again."] }, true);
    } else if (e.code === "validation" && e.field === "run_at") {
      setTimeError(e.message);
      setFocus({ on: "time" });
    } else if (e.code === "validation" && (e.details?.fields || e.field?.startsWith("answers."))) {
      const { rest, focused } = refuse(e.details?.fields ?? { [e.field!.slice("answers.".length)]: e.message });
      if (rest.length > 0) show({ tone: "error", lines: rest }, !focused);
    } else if (e.code === "network") {
      show({ tone: "error", lines: [lostText(context)] }, true);
    } else {
      show({ tone: "error", lines: [e.message] }, true);
    }
  };

  const send = async (body: () => Omit<DeploymentRequestCreate, "action" | "hold_id" | "replaces">) => {
    if (!check()) return;
    setNotice(undefined);
    setSending(true);
    try {
      const done = await submitDeployment(target.setupId, {
        action,
        hold_id: target.holdId,
        ...body(),
        ...(change && target.last ? { replaces: target.last.id } : {}),
      });
      toast.push(acceptedText(context, done), "success");
      onDone();
    } catch (e) {
      const err = asApiError(e);
      if (err.status === 401) {
        // The app is on its way to the sign-in page and this dialog, with its answers, is gone.
        toast.push(`Your session ended. The request for ${setup} was not sent. Sign in and fill in the form again.`, "warning");
        return;
      }
      await refused(err);
      setSending(false);
    }
    reload();
  };

  return {
    when,
    setWhen: (w: When) => {
      setWhenOnly(w);
      setTimeError(undefined);
    },
    timeError,
    sending,
    dead,
    setDead,
    setNotice,
    top: banner ?? notice,
    send,
    unsure,
    bannerRef,
    bodyRef,
    closeRef,
  };
}

/** The dialog around it: the banner first, then the body; one sentence and Close when nothing can be put right. */
export function RequestDialog({
  state: s,
  title,
  submitLabel,
  destructive,
  ready = true,
  onSend,
  onClose,
  fallbackFocus,
  children,
}: {
  state: RequestDialogState;
  title: string;
  submitLabel: string;
  /** Red, for an undeploy. */
  destructive?: boolean;
  /** False while there is nothing to send yet. */
  ready?: boolean;
  onSend: () => void;
  onClose: () => void;
  fallbackFocus?: RefObject<HTMLElement>;
  children: ReactNode;
}) {
  return (
    <Modal
      open
      title={title}
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={s.sending}
      fallbackFocus={fallbackFocus}
      footer={
        s.dead ? (
          <span ref={s.closeRef}>
            <Button onClick={onClose}>Close</Button>
          </span>
        ) : (
          <SendFooter label={submitLabel} destructive={destructive} sending={s.sending} disabled={!ready} onSend={onSend}>
            <Button disabled={s.sending} onClick={onClose}>
              Cancel
            </Button>
          </SendFooter>
        )
      }
    >
      {s.dead ? (
        <p role="alert">{s.dead}</p>
      ) : (
        <div ref={s.bodyRef} className={styles.deployForm}>
          {s.top ? (
            <div ref={s.bannerRef} tabIndex={-1}>
              <Alert tone={s.top.tone}>
                {s.top.lines.map((l, i) => (
                  <p key={i} className={styles.bannerLine}>{l}</p>
                ))}
              </Alert>
            </div>
          ) : null}
          {children}
        </div>
      )}
    </Modal>
  );
}

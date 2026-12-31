// SPDX-License-Identifier: MIT
// The Deploy dialog and Change of a scheduled deployment (UX 3 to 5, 6.3): the admin's form and When. The answers, secrets
// included, live in this component's state only: the page mounts it when it opens and unmounts it when it closes, so
// nothing is kept (DEP-5). No answer goes into a message, a log line, storage or the URL.
import { useEffect, useRef, useState } from "react";
import { Alert, Button, DeploymentFields, FormArrivalFocus, useDeploymentForm, useToast, WhenFields, whenRunAt, type FormField } from "../../components";
import { useBrand } from "../../shell/brand";
import { deadEnd, earlierAnswers, getDeploymentForm, getDeploymentRequest, type DeploymentForm } from "./deploymentApi";
import { asApiError, RequestDialog, useRequestDialog, type RequestDialogProps } from "./requestDialog";

const NO_FIELDS: readonly FormField[] = [];

export function DeployDialog(props: RequestDialogProps) {
  const { target, onClose, reload, fallbackFocus } = props;
  const { setup, justAcquired = false, change = false } = target;
  const toast = useToast();
  const brand = useBrand();
  const [saved, setSaved] = useState<DeploymentForm>();
  const [loadError, setLoadError] = useState<string>();
  const form = useDeploymentForm(saved?.fields ?? NO_FIELDS);
  const [given, setGiven] = useState<readonly string[]>([]);
  const filled = useRef(false);
  const opened = useRef<Element | null>(null);

  /** Loads the form, and the first time also the answers of the request to change, or of a deploy that failed or was cancelled (UX 3). */
  const load = async () => {
    setLoadError(undefined);
    const { last } = target;
    const again = !filled.current && last?.action === "deploy" && (change || last.phase === "failed" || last.phase === "cancelled");
    try {
      const [next, earlier] = await Promise.all([
        getDeploymentForm(),
        again ? getDeploymentRequest(last.id).catch(() => null) : undefined,
      ]);
      filled.current = true;
      if (earlier) {
        const before = earlierAnswers(earlier);
        const secrets = before.given.filter((key) => next.fields.some((f) => f.key === key && f.type === "secret"));
        form.fill(before.values);
        setGiven(secrets);
        if (secrets.length > 0)
          dialog.setNotice({
            tone: "warning",
            lines: [`Type your secret answers again. ${brand.name} did not keep them, and a blank one now means automation's default.`],
          });
      } else if (earlier === null) {
        dialog.setNotice({ tone: "info", lines: ["Your earlier answers could not be loaded."] });
      }
      setSaved(next);
    } catch (e) {
      const err = asApiError(e);
      const end = err.code === "not_configured" ? deadEnd(err, { setup, change, justAcquired }) : undefined;
      if (end) {
        dialog.setDead(end);
        reload();
      } else {
        setSaved(undefined);
        setLoadError(`${err.message}${justAcquired ? ` You still hold ${setup}.` : ""}`);
      }
    }
  };
  const dialog = useRequestDialog("deploy", props, {
    form,
    loadForm: load,
    notice: justAcquired
      ? { tone: "info", lines: [`You now hold ${setup}. If you close this form you keep it, and can deploy it later.`] }
      : undefined,
  });
  const { when, sending } = dialog;

  useEffect(() => {
    opened.current = document.activeElement; // where the dialog put the focus
    void load();
    // Once, when the dialog opens.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const send = () => {
    if (saved) void dialog.send(() => ({ form_revision: saved.revision, answers: form.answers(), run_at: whenRunAt(when) }));
  };

  const close = () => {
    if (justAcquired && !dialog.dead && !dialog.unsure.current) toast.push(`You still hold ${setup}. No deployment was requested.`);
    onClose();
  };

  const label = change ? (when.later ? "Save and schedule" : "Save and deploy now") : when.later ? "Schedule deployment" : "Deploy now";
  return (
    <RequestDialog
      state={dialog}
      title={change ? `Change deployment of ${setup}` : `Deploy ${setup}`}
      submitLabel={label}
      ready={!!saved}
      onSend={send}
      onClose={close}
      fallbackFocus={fallbackFocus}
    >
      {saved ? (
        <>
          {target.offeredTo ? (
            <Alert tone="info">
              You have offered {setup} to {target.offeredTo}. If the transfer is accepted, this request is cancelled.
            </Alert>
          ) : null}
          <DeploymentFields form={form} disabled={sending} givenBefore={given} />
          <WhenFields value={when} onChange={dialog.setWhen} error={dialog.timeError} disabled={sending} setup={setup} />
          <FormArrivalFocus opened={opened} />
        </>
      ) : loadError ? (
        <>
          <Alert tone="error">{loadError}</Alert>
          <div>
            <Button onClick={() => void load()}>Retry</Button>
          </div>
        </>
      ) : (
        <p role="status">Loading the form…</p>
      )}
    </RequestDialog>
  );
}

// SPDX-License-Identifier: MIT
// The test request (UX 10.6, DEP-28): the saved form, filled in as a developer would, sent to automation marked as a test.
// The answers, secrets included, live in this dialog's state only and go with it on close.
import { useEffect, useRef, useState, type RefObject } from "react";
import { ApiError } from "../../api/client";
import {
  Alert,
  Button,
  DeploymentFields,
  FormArrivalFocus,
  Modal,
  SendFooter,
  useDeploymentForm,
  type AlertTone,
  type FormField,
} from "../../components";
import { useApi } from "../../hooks/useApi";
import shared from "../admin-shared/admin.module.css";
import { getForm, sendTestRequest, type TestResult } from "./api";
import styles from "./automation.module.css";
import { notDelivered, seconds } from "./wording";

const NO_FIELDS: readonly FormField[] = [];

interface Banner {
  tone: AlertTone;
  lines: string[];
}

export function TestRequestDialog({
  onClose,
  onSent,
  fallbackFocus,
}: {
  onClose: () => void;
  /** A call was made and logged, whatever its outcome. */
  onSent: () => void;
  fallbackFocus?: RefObject<HTMLElement>;
}) {
  const saved = useApi(getForm);
  const form = useDeploymentForm(saved.data?.fields ?? NO_FIELDS);
  const [sending, setSending] = useState(false);
  const [banner, setBanner] = useState<Banner>();
  const [focusBanner, setFocusBanner] = useState(false);
  const bannerRef = useRef<HTMLDivElement>(null);
  const opened = useRef<Element | null>(null);
  useEffect(() => {
    opened.current = document.activeElement; // where the dialog put the focus
  }, []);
  useEffect(() => {
    if (!banner) return;
    bannerRef.current?.scrollIntoView?.({ block: "nearest" });
    if (focusBanner) bannerRef.current?.focus();
  }, [banner, focusBanner]);

  const show = (next: Banner | undefined, focus: boolean) => {
    setBanner(next);
    setFocusBanner(focus);
  };

  const outcome = (r: TestResult) => {
    form.clearErrors();
    if (r.outcome === "accepted") {
      show({ tone: "success", lines: [`Accepted by automation in ${seconds(r.duration_ms)}. Nothing was stored or deployed.`] }, false);
    } else if (r.outcome === "refused") {
      const { rest, focused } = form.refuse(r.fields);
      const lines = [`Refused by automation in ${seconds(r.duration_ms)}. A developer would see these messages.`];
      if (r.message) lines.push(`Automation: ${r.message}`);
      show({ tone: "warning", lines: [...lines, ...rest] }, !focused);
    } else {
      const { text, advice } = notDelivered(r.reason, r.http_status ? `HTTP ${r.http_status}` : null);
      show({ tone: "error", lines: [`Not delivered. ${text} ${advice}`] }, true);
    }
  };

  const send = async () => {
    const problem = form.check();
    if (problem !== undefined) {
      show(problem ? { tone: "error", lines: [problem] } : undefined, false);
      return;
    }
    setBanner(undefined);
    setSending(true);
    try {
      outcome(await sendTestRequest(form.answers()));
      onSent();
    } catch (e) {
      const fields = e instanceof ApiError ? e.details?.fields : undefined;
      if (fields) {
        // The server's own check: automation was not called.
        const { rest, focused } = form.refuse(fields);
        show(rest.length > 0 ? { tone: "error", lines: rest } : undefined, !focused);
      } else {
        show({ tone: "error", lines: [e instanceof ApiError ? e.message : "The test request could not be sent."] }, true);
      }
    } finally {
      setSending(false);
    }
  };

  const ready = saved.data !== undefined;
  return (
    <Modal
      open
      title="Send a test request"
      onClose={onClose}
      dismissOnBackdrop={false}
      busy={sending}
      fallbackFocus={fallbackFocus}
      footer={
        <SendFooter label="Send test request" sending={sending} disabled={!ready} onSend={() => void send()}>
          <Button disabled={sending} onClick={onClose}>
            Close
          </Button>
        </SendFooter>
      }
    >
      <div className={shared.region}>
        {banner ? (
          <div ref={bannerRef} tabIndex={-1}>
            <Alert tone={banner.tone}>
              {banner.lines.map((l, i) => (
                <p key={i} className={styles.lines}>
                  {l}
                </p>
              ))}
            </Alert>
          </div>
        ) : null}
        {ready ? (
          <>
            <p className={shared.note}>Fill in the form as a developer would. Automation checks the answers and deploys nothing.</p>
            <DeploymentFields form={form} disabled={sending} />
            <FormArrivalFocus opened={opened} />
          </>
        ) : saved.loading ? (
          <p role="status">Loading the form…</p>
        ) : (
          <>
            <Alert tone="error">{saved.error?.message ?? "Could not load the form."}</Alert>
            <div>
              <Button onClick={saved.reload}>Retry</Button>
            </div>
          </>
        )}
      </div>
    </Modal>
  );
}

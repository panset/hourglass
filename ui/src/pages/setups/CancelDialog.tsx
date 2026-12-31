// SPDX-License-Identifier: MIT
// Cancel deployment and Cancel undeploy (UX 6.4, DEP-12): a confirmation, because the answers cannot be brought back.
import { useState, type RefObject } from "react";
import { ApiError } from "../../api/client";
import { ConfirmDialog, formatDateTimeZone, useToast } from "../../components";
import { cancelDeployment, type RowRequest } from "./deploymentApi";

export function CancelDialog({
  setup,
  request: r,
  onClose,
  onDone,
  reload,
  fallbackFocus,
}: {
  setup: string;
  /** As it was when the dialog opened. */
  request: RowRequest;
  onClose: () => void;
  onDone: () => void;
  reload: () => void;
  fallbackFocus?: RefObject<HTMLElement>;
}) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const noun = r.action === "deploy" ? "deployment" : "undeploy";

  const confirm = async () => {
    setBusy(true);
    setError(undefined);
    try {
      await cancelDeployment(r.id);
      toast.push(`Cancelled the ${noun} of ${setup}.`, "success");
      onDone();
    } catch (e) {
      const code = e instanceof ApiError ? e.code : undefined;
      setError(
        code === "conflict"
          ? "It has already started and cannot be cancelled."
          : code === "request_ended"
            ? "This request has already ended."
            : e instanceof ApiError
              ? e.message
              : "Cancel failed.",
      );
      setBusy(false);
    }
    reload();
  };

  return (
    <ConfirmDialog
      open
      title={`Cancel the ${noun} of ${setup}?`}
      confirmLabel={`Cancel ${noun}`}
      cancelLabel="Keep it"
      destructive
      busy={busy}
      error={error}
      onConfirm={() => void confirm()}
      onCancel={onClose}
      fallbackFocus={fallbackFocus}
    >
      <p>
        {r.phase === "scheduled" ? `It will not run on ${formatDateTimeZone(r.run_at ?? "")}.` : "Automation has not started it."} You keep holding {setup}, and can
        ask again at any time.
      </p>
    </ConfirmDialog>
  );
}

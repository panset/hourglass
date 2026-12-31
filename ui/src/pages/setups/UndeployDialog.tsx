// SPDX-License-Identifier: MIT
// The Undeploy dialog and Change of a scheduled undeploy (UX 6.3 and 7): When, and whether to release the setup afterwards.
import { useId, useState } from "react";
import { Alert, WhenFields, whenRunAt } from "../../components";
import { RequestDialog, useRequestDialog, type RequestDialogProps } from "./requestDialog";
import styles from "./setups.module.css";

export function UndeployDialog(props: RequestDialogProps) {
  const { target, onClose, fallbackFocus } = props;
  const { setup, last, change = false } = target;
  const dialog = useRequestDialog("undeploy", props);
  const { when, sending } = dialog;
  // Not ticked to begin with (DEP-19); a change starts from what the request says.
  const [release, setRelease] = useState(change && !!last?.release_when_deleted);
  const sentenceId = useId();
  // The row reads "Releases when the setup is gone": a new request takes the place of that one.
  const replacesRelease = !change && last?.action === "undeploy" && last.phase === "succeeded" && !last.confirmed && last.release_when_deleted;

  const label = change ? (when.later ? "Save and schedule" : "Save and undeploy now") : when.later ? "Schedule undeploy" : "Undeploy now";
  return (
    <RequestDialog
      state={dialog}
      title={change ? `Change undeploy of ${setup}` : `Undeploy ${setup}`}
      submitLabel={label}
      destructive
      onSend={() => void dialog.send(() => ({ run_at: whenRunAt(when), release_when_deleted: release }))}
      onClose={onClose}
      fallbackFocus={fallbackFocus}
    >
      {replacesRelease ? (
        <Alert tone="info">{setup} is set to be released when it is gone. A new request replaces that. Tick the box to keep it.</Alert>
      ) : null}
      <p className={styles.bannerLine}>Automation deletes what is deployed on {setup}.</p>
      <WhenFields
        value={when}
        onChange={dialog.setWhen}
        error={dialog.timeError}
        disabled={sending}
        waiting={`Until then ${setup} stays deployed and you keep paying for it.`}
      />
      <div>
        <label className={styles.releaseOption}>
          <input
            type="checkbox"
            aria-describedby={sentenceId}
            disabled={sending}
            checked={release}
            onChange={(e) => setRelease(e.target.checked)}
          />
          <span>Release {setup} when it is deleted</span>
        </label>
        <p id={sentenceId} role="status" className={styles.releaseNote}>
          {release
            ? `${setup} is released once automation has finished and it is no longer reported deployed. You stop paying then. If the undeploy fails, you keep holding it and keep paying.`
            : `You keep holding ${setup} and keep paying for it until you release it.`}
        </p>
      </div>
    </RequestDialog>
  );
}

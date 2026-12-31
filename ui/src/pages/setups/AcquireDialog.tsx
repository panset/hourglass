// SPDX-License-Identifier: MIT
// The confirmation of an acquire (HOLD-1). "Acquire and deploy" is there only when the API offers it for this setup (DEP-8).
import { Alert, Button, Modal } from "../../components";
import { formatMultiplier, formatRate } from "../../lib/format";
import type { Setup, SetupList } from "../usage/holdApi";

export interface AcquireDialogProps {
  setup: Setup;
  list: SetupList | undefined;
  busy: boolean;
  error?: string;
  onAcquire: (thenDeploy: boolean) => void;
  onCancel: () => void;
}

export function AcquireDialog({ setup, list, busy, error, onAcquire, onCancel }: AcquireDialogProps) {
  const cost = setup.cost_per_hour_tokens;
  const canDeploy = setup.automation?.can_acquire_and_deploy === true;
  return (
    <Modal
      open
      title={`Acquire ${setup.name}?`}
      onClose={onCancel}
      busy={busy}
      footer={
        <>
          <Button variant="primary" disabled={busy} onClick={() => onAcquire(false)}>
            Acquire
          </Button>
          {canDeploy ? (
            <Button disabled={busy} onClick={() => onAcquire(true)}>
              Acquire and deploy
            </Button>
          ) : null}
          <Button disabled={busy} onClick={onCancel} data-autofocus="">
            Cancel
          </Button>
        </>
      }
    >
      <p>
        Cost now {formatRate(cost.now)} tokens / h, up to {formatRate(cost.at_peak)} tokens / h at the highest multiplier
        {list?.pricing ? ` (${formatMultiplier(list.pricing.peak_multiplier)})` : ""}.
      </p>
      {list?.metering_description ? <p>Charging starts: {list.metering_description}.</p> : null}
      {canDeploy ? (
        <p>
          Automation can deploy {setup.name} for you, now or at a set time. Acquire and deploy opens the form next. You can also ask
          later.
        </p>
      ) : null}
      {error ? <Alert tone="error">{error}</Alert> : null}
    </Modal>
  );
}

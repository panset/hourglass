// SPDX-License-Identifier: MIT
import { useState } from "react";
import { ApiError, api } from "../../api/client";
import type { components } from "../../api/schema.gen";
import { Alert, Button, Field, Input, Modal, useToast } from "../../components";
import { formatRate } from "../../lib/format";
import type { Setup } from "../usage/holdApi";

type Transfer = components["schemas"]["HoldTransfer"];

interface Props {
  setup?: Setup;
  block?: string;
  onClose: () => void;
  reload: () => void;
}

export function TransferDialog({ setup, block, onClose, reload }: Props) {
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const toast = useToast();
  if (!setup?.holder) {
    return (
      <Modal open title="Transfer changed" onClose={onClose} footer={<Button onClick={onClose}>Close</Button>}>
        <p>This transfer is no longer current. Check the Setups page for the latest offer.</p>
      </Modal>
    );
  }
  const holder = setup.holder;
  const name = setup.name;
  const incoming = holder.transfer_offered;
  const offering = holder.is_you && !holder.transfer_to;
  const { now, at_peak: peak } = setup.cost_per_hour_tokens;

  async function submit(request: Transfer) {
    setBusy(true);
    setError(undefined);
    try {
      await api.post<void>(`/api/v1/holds/${holder.hold_id}/transfer`, request);
      const message = request.action === "offer" ? "Transfer offered"
        : request.action === "accept" ? "Ownership accepted"
        : incoming ? "Transfer declined" : "Transfer cancelled";
      toast.push(`${message} for ${name}.`, "success");
      onClose();
      reload();
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Transfer failed. Try again.");
      setBusy(false);
      reload();
    }
  }

  return (
    <Modal
      open
      title={incoming ? `Take ownership of ${setup.name}?` : `Transfer ${setup.name}`}
      busy={busy}
      onClose={onClose}
      dismissOnBackdrop={!offering}
      footer={
        <>
          {offering ? (
            <Button variant="primary" form="offer-transfer" type="submit" disabled={busy || !email.trim()}>
              Offer transfer
            </Button>
          ) : (
            <>
              {incoming ? (
                <Button variant="primary" disabled={busy || !!block || !holder.offer_version}
                  onClick={() => void submit({ action: "accept", offer_version: holder.offer_version })}>
                  Accept transfer
                </Button>
              ) : null}
              <Button disabled={busy || !holder.offer_version} onClick={() => void submit({ action: "cancel", offer_version: holder.offer_version })}>
                {incoming ? "Decline" : "Cancel transfer"}
              </Button>
            </>
          )}
          <Button disabled={busy} onClick={onClose}>Close</Button>
        </>
      }
    >
      {incoming ? (
        <>
          <p>{holder.name} offered you this setup. It stays reserved and you take over future charges when you accept.</p>
          <p>Current rate {formatRate(now)} tokens / h, up to {formatRate(peak)} tokens / h at peak demand.</p>
          {block ? <Alert tone="warning">{block}</Alert> : null}
        </>
      ) : (
        <>
          {offering ? (
            <form id="offer-transfer" onSubmit={(event) => {
              event.preventDefault();
              if (!busy) void submit({ action: "offer", email: email.trim() });
            }}>
              <Field label="Recipient’s sign-in email">
                {(p) => <Input {...p} type="email" required data-autofocus="" value={email}
                  disabled={busy} onChange={(e) => setEmail(e.target.value)} />}
              </Field>
            </form>
          ) : <p>Waiting for {holder.transfer_to} to accept.</p>}
          <p>You keep the setup and its charges until the recipient accepts on the Setups page. No teardown is needed.</p>
        </>
      )}
      {error ? <Alert tone="error">{error}</Alert> : null}
    </Modal>
  );
}

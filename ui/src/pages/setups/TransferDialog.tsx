// SPDX-License-Identifier: MIT
import { useState } from "react";
import { ApiError, api } from "../../api/client";
import type { components } from "../../api/schema.gen";
import { Alert, Button, Modal, useToast } from "../../components";
import { formatRate } from "../../lib/format";
import type { Hold, Setup } from "../usage/holdApi";
import { openRequestOfSetup, transferNote } from "./openRequest";
import { RecipientInput } from "./RecipientInput";
import styles from "./setups.module.css";

type Transfer = components["schemas"]["HoldTransfer"];

export interface TransferSelection {
  holdId: number;
  version?: number;
}

interface ActionsProps {
  holdId: number;
  pending: boolean;
  disabled: boolean;
  onTransfer: () => void;
  onRelease: () => void;
}

export function OwnerActions({ holdId, pending, disabled, onTransfer, onRelease }: ActionsProps) {
  return (
    <span className={styles.ownerActions}>
      <Button disabled={disabled} onClick={onTransfer}>{pending ? "Transfer pending" : "Transfer"}</Button>
      <Button disabled={disabled} data-release={holdId} onClick={onRelease}>Release</Button>
    </span>
  );
}

interface Props {
  hold?: Hold;
  setup?: Setup;
  block?: string;
  onClose: () => void;
  reload: () => void;
}

export function TransferDialog({ setup, hold, block, onClose, reload }: Props) {
  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const toast = useToast();
  const holder = setup?.holder ?? hold;
  if (!holder) {
    return (
      <Modal open title="Transfer changed" onClose={onClose} footer={<Button onClick={onClose}>Close</Button>}>
        <p>This transfer is no longer current. Check the Setups page for the latest offer.</p>
      </Modal>
    );
  }
  const name = setup?.name ?? hold?.setup_name;
  const holdId = "hold_id" in holder ? holder.hold_id : holder.id;
  const incoming = setup?.holder?.transfer_offered;
  const offering = !incoming && !holder.transfer_to;
  // Only the owner reads of the request: the recipient's dialog says nothing about it.
  const request = incoming ? undefined : setup ? openRequestOfSetup(setup) : hold?.open_request;
  const cost = setup?.cost_per_hour_tokens;
  const validEmail = /^[^\s@]+@[^\s@]+$/.test(email.trim());

  async function submit(request: Transfer) {
    setBusy(true);
    setError(undefined);
    try {
      await api.post<void>(`/api/v1/holds/${holdId}/transfer`, request);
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
      title={incoming ? `Take ownership of ${name}?` : `Transfer ${name}`}
      busy={busy}
      onClose={onClose}
      dismissOnBackdrop={!offering}
      footer={
        <>
          {offering ? (
            <Button variant="primary" form="offer-transfer" type="submit" disabled={busy || !validEmail}>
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
      {incoming && cost ? (
        <>
          <p>{setup?.holder?.name} offered you this setup. It stays reserved and you take over future charges when you accept.</p>
          <p>Current rate {formatRate(cost.now)} tokens / h, up to {formatRate(cost.at_peak)} tokens / h at peak demand.</p>
          {block ? <Alert tone="warning">{block}</Alert> : null}
        </>
      ) : (
        <>
          {offering ? (
            <form id="offer-transfer" onSubmit={(event) => {
              event.preventDefault();
              if (!busy && validEmail) void submit({ action: "offer", email: email.trim() });
            }}>
              <RecipientInput holdId={holdId} value={email} onChange={setEmail} disabled={busy} />
            </form>
          ) : <p>Waiting for {holder.transfer_to} to accept.</p>}
          <p>You keep the setup and its charges until the recipient accepts on the Setups page. No teardown is needed.</p>
          {request && name ? <Alert tone="warning">{transferNote(name, request)}</Alert> : null}
        </>
      )}
      {error ? <Alert tone="error">{error}</Alert> : null}
    </Modal>
  );
}

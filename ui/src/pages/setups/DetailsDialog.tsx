// SPDX-License-Identifier: MIT
// The details dialog of a setup (UI-18) with, on the viewer's own hold, what can be done with its request (UX 6.2).
import { useEffect, useRef, type RefObject } from "react";
import { Button, Modal } from "../../components";
import { SetupPanel, type SetupSnapshot } from "./SetupPanel";
import styles from "./setups.module.css";

/** An action of the footer. Each closes the details and opens its own dialog. */
export type DetailsAction = "change" | "cancel" | "again";
/** Where the focus starts: a heading, or the button of a dialog that was dismissed. */
export type DetailsFocus = "price" | "deployment" | DetailsAction;

function actionsOf({ setup }: SetupSnapshot): { kind: DetailsAction; label: string }[] {
  const a = setup.automation;
  const r = a?.request;
  if (!r) return [];
  const deploy = r.action === "deploy";
  return [
    ...(r.can_change ? [{ kind: "change" as const, label: "Change" }] : []),
    ...(r.can_cancel ? [{ kind: "cancel" as const, label: deploy ? "Cancel deployment" : "Cancel undeploy" }] : []),
    ...(r.phase === "failed" && (deploy ? a.can_deploy : a.can_undeploy) ? [{ kind: "again" as const, label: deploy ? "Deploy again" : "Undeploy again" }] : []),
  ];
}

export function DetailsDialog({
  snapshot,
  listed,
  focus,
  onAction,
  onClose,
  fallbackFocus,
}: {
  snapshot: SetupSnapshot;
  /** False when the newest list no longer has the setup: the values are old and nothing can be done with them. */
  listed: boolean;
  focus: DetailsFocus;
  onAction: (kind: DetailsAction) => void;
  onClose: () => void;
  fallbackFocus: RefObject<HTMLElement>;
}) {
  const actions = listed ? actionsOf(snapshot) : [];
  const onButton = actions.some((a) => a.kind === focus);
  const hasRequest = !!snapshot.setup.automation?.request;
  const heading = focus === "price" || (focus === "deployment" && !hasRequest) ? "price" : focus === "deployment" ? "deployment" : undefined;

  // A refresh can take away the action that has the focus: it goes to Close then.
  const footerRef = useRef<HTMLSpanElement>(null);
  const onAnAction = useRef(false);
  useEffect(() => {
    if (!onAnAction.current || document.activeElement !== document.body) return;
    onAnAction.current = false;
    footerRef.current?.querySelector<HTMLElement>("[data-close]")?.focus();
  });

  return (
    <Modal
      open
      title={`Details: ${snapshot.setup.name}`}
      onClose={onClose}
      footer={
        <span
          ref={footerRef}
          className={styles.detailsFooter}
          onFocus={(e) => (onAnAction.current = !(e.target as HTMLElement).hasAttribute("data-close"))}
          onBlur={() => (onAnAction.current = false)}
        >
          {actions.map((a) => (
            <Button key={a.kind} data-autofocus={a.kind === focus ? "" : undefined} onClick={() => onAction(a.kind)}>
              {a.label}
            </Button>
          ))}
          <Button data-close="" data-autofocus={heading === undefined && !onButton ? "" : undefined} onClick={onClose}>
            Close
          </Button>
        </span>
      }
      fallbackFocus={fallbackFocus}
    >
      <SetupPanel snapshot={snapshot} listed={listed} autoFocus={heading} />
    </Modal>
  );
}

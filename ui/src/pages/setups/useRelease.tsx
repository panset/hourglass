// SPDX-License-Identifier: MIT
// Release on Setups and on My usage (HOLD-2, DEP-19; UX 8.2). It is sent at once, with one exception: when the page showed an
// open request for the hold, the page's list is read again first, and while a deploy is due or in progress the holder is asked.
import { useEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { ApiError } from "../../api/client";
import { ConfirmDialog, useToast } from "../../components";
import { isPendingRelease, releaseHold } from "../usage/holdApi";
import { isDeploying, releasedText, type OpenRequest } from "./openRequest";

/** The viewer's hold as a page shows it. */
export interface ShownHold {
  holdId: number;
  setup: string;
  request?: OpenRequest;
  /** A release was requested already. */
  releasing?: boolean;
}

interface Options {
  /** Reads the page's list again and finds the hold in it; undefined when the viewer no longer has it. Rejects when that is not known. */
  readAgain: (h: ShownHold) => Promise<ShownHold | undefined>;
  /** After a release. */
  reload: () => void;
  headingRef: RefObject<HTMLElement>;
}

export function useRelease({ readAgain, reload, headingRef }: Options): {
  /** The hold whose buttons are disabled. */
  releasing: number | null;
  error: string | undefined;
  release: (h: ShownHold) => Promise<void>;
  dialog: ReactNode;
} {
  const toast = useToast();
  const [releasing, setReleasing] = useState<number | null>(null);
  const [error, setError] = useState<string>();
  // The hold as it was read when the question was asked: a refresh does not change the dialog.
  const [asking, setAsking] = useState<ShownHold>();
  const [busy, setBusy] = useState(false);
  const [refusal, setRefusal] = useState<string>();
  // Where the focus goes when the question is closed. The dialog cannot know: Release was disabled when it opened.
  const back = useRef<{ holdId?: number }>();
  useEffect(() => {
    if (asking || !back.current) return;
    const { holdId } = back.current;
    back.current = undefined;
    const button = holdId === undefined ? null : document.querySelector<HTMLElement>(`[data-release="${holdId}"]`);
    (button ?? headingRef.current)?.focus();
  }, [asking, headingRef]);

  const send = async (h: ShownHold) => {
    const done = await releaseHold(h.holdId);
    toast.push(releasedText(h.setup, isPendingRelease(done), h.request), "success");
    reload();
  };
  const messageOf = (e: unknown) => (e instanceof ApiError ? e.message : "Release failed.");

  const release = async (shown: ShownHold) => {
    setReleasing(shown.holdId);
    setError(undefined);
    try {
      let hold: ShownHold | undefined = shown;
      if (shown.request) {
        try {
          hold = await readAgain(shown);
        } catch {
          setError(`Could not check ${shown.setup}, so nothing was released. Try again.`);
          return;
        }
        if (!hold) {
          setError(`You no longer hold ${shown.setup}. Nothing was released.`);
          return;
        }
        if (hold.releasing) return;
        if (isDeploying(hold.request)) {
          setRefusal(undefined);
          setAsking(hold);
          return;
        }
      }
      await send(hold);
    } catch (e) {
      setError(messageOf(e));
    } finally {
      setReleasing(null);
    }
  };

  // The holder has said yes, whatever became of the deploy meanwhile: no further read.
  const confirm = async (h: ShownHold) => {
    setBusy(true);
    setRefusal(undefined);
    try {
      await send(h);
      back.current = {};
      setAsking(undefined);
    } catch (e) {
      setRefusal(messageOf(e));
    } finally {
      setBusy(false);
    }
  };
  const keep = (h: ShownHold) => {
    back.current = { holdId: h.holdId };
    setAsking(undefined);
  };

  return {
    releasing,
    error,
    release,
    dialog: asking ? (
      <ConfirmDialog
        open
        title={`Release ${asking.setup}?`}
        confirmLabel="Release"
        cancelLabel="Keep it"
        destructive
        busy={busy}
        error={refusal}
        onConfirm={() => void confirm(asking)}
        onCancel={() => keep(asking)}
        fallbackFocus={headingRef}
      >
        <p>
          {asking.request?.phase === "in_progress"
            ? `Automation is deploying ${asking.setup} now, and may still finish after you release it.`
            : `Automation has been asked to deploy ${asking.setup}, and may still do so after you release it.`}
        </p>
      </ConfirmDialog>
    ) : null,
  };
}

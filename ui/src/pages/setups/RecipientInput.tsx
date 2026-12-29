// SPDX-License-Identifier: MIT
import { useEffect, useId, useState } from "react";
import { api } from "../../api/client";
import type { components } from "../../api/schema.gen";
import { Field, Input } from "../../components";
import styles from "./setups.module.css";

type Recipient = components["schemas"]["TransferRecipient"];

interface Props {
  holdId: number;
  value: string;
  onChange: (value: string) => void;
  disabled: boolean;
}

export function RecipientInput({ holdId, value, onChange, disabled }: Props) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const [result, setResult] = useState<{ query: string; recipients?: Recipient[] }>();
  const query = open && !disabled ? value.trim() : "";
  const matches = query && result?.query === query ? result.recipients : undefined;
  const expanded = !!matches?.length;

  useEffect(() => {
    if (!query) return;
    const controller = new AbortController();
    const { signal } = controller;
    const timer = window.setTimeout(async () => {
      try {
        const path = `/api/v1/holds/${holdId}/transfer-recipients?q=${encodeURIComponent(query)}`;
        const { recipients } = await api.get<{ recipients: Recipient[] }>(path, { signal });
        if (!signal.aborted) setResult({ query, recipients });
      } catch {
        if (!signal.aborted) setResult({ query });
      }
    }, 180);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [holdId, query]);

  useEffect(() => {
    if (active >= 0) document.getElementById(`${id}-${active}`)?.scrollIntoView?.({ block: "nearest" });
  }, [active, id]);

  function close() {
    setOpen(false);
    setActive(-1);
    setResult(undefined);
  }

  function select(person: Recipient) {
    onChange(person.email);
    close();
  }

  return (
    <Field label="Recipient’s sign-in email">
      {(p) => (
        <>
          <Input {...p} type="text" inputMode="email" autoCapitalize="none" spellCheck={false} required autoComplete="off" placeholder="Search by name or email"
            role="combobox" aria-autocomplete="list" aria-expanded={expanded}
            aria-controls={expanded ? id : undefined}
            aria-activedescendant={expanded && active >= 0 ? `${id}-${active}` : undefined}
            value={value} disabled={disabled}
            onBlur={(e) => {
              // Keep the footer in place between pointer down and click.
              if (!e.relatedTarget?.closest("button")) close();
            }}
            onFocus={() => setOpen(true)}
            onChange={(e) => {
              onChange(e.target.value);
              setOpen(true);
              setActive(-1);
            }}
            onKeyDown={(e) => {
              if (e.nativeEvent.isComposing) return;
              if (e.key === "Tab") close();
              if (e.key === "Escape" && query) {
                e.preventDefault();
                e.stopPropagation();
                close();
              } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                e.preventDefault();
                setOpen(true);
                if (!matches?.length) return;
                const last = matches.length - 1;
                setActive(e.key === "ArrowDown" ? (active + 1) % matches.length : active <= 0 ? last : active - 1);
              } else if (e.key === "Enter" && matches?.[active]) {
                e.preventDefault();
                select(matches[active]);
              }
            }}
          />
          {expanded && (
            <ul className={styles.recipients} role="listbox" aria-label="Matching teammates" id={id}>
              {matches.map((person, i) => (
                <li key={person.email} id={`${id}-${i}`} role="option" aria-selected={active === i}
                  onMouseDown={(e) => e.preventDefault()} onClick={() => select(person)}>
                  {person.name !== person.email && <strong>{person.name}</strong>}
                  <span>{person.email}</span>
                </li>
              ))}
            </ul>
          )}
          {query && result?.query === query && !expanded && (
            <span className={styles.selectorHelp} role="status">
              {matches ? "No matching teammates." : "Search unavailable. Enter the full sign-in email."}
            </span>
          )}
        </>
      )}
    </Field>
  );
}

// SPDX-License-Identifier: MIT
// A person's tokens per day as a tiny bar strip (UX 3.3): one bar per day so far, no axis, today in the accent blue,
// zero days as 1 px stubs. Each strip is scaled to its own busiest day. The numbers in the name are API fields.
import { formatDay, formatRate } from "../../lib/format";
import type { TeamMember } from "./api";

const W = 112;
const H = 24;
const GAP = 1;

/** The accessible name: average, the busiest day and today (UX 3.3). */
export function stripLabel(name: string, member: TeamMember, dates: readonly string[]): string {
  const { average_tokens, highest, debited_tokens } = member.days;
  const today = debited_tokens.length > 0 ? debited_tokens[debited_tokens.length - 1]! : 0;
  const top = highest ? `, highest ${formatRate(highest.tokens)} on ${formatDay(highest.date)}` : "";
  void dates;
  return `Tokens per day for ${name}: average ${formatRate(average_tokens)}${top}, today ${formatRate(today)}`;
}

export function MicroStrip({ label, days, dates }: { label: string; days: readonly number[]; dates: readonly string[] }) {
  const n = days.length;
  const max = Math.max(...days, 0);
  const barW = n > 0 ? Math.max(1, (W - GAP * (n - 1)) / n) : 0;
  return (
    <svg width={W} height={H} viewBox={`0 0 ${W} ${H}`} role="img" aria-label={label} style={{ flex: "none" }}>
      {days.map((v, i) => {
        const h = max > 0 && v > 0 ? Math.max(2, (v / max) * H) : 1;
        const today = i === n - 1;
        return (
          <rect
            key={dates[i] ?? i}
            data-testid="strip-bar"
            data-today={today ? "true" : undefined}
            x={i * (barW + GAP)}
            y={H - h}
            width={barW}
            height={h}
            fill={today ? "#1D4ED8" : "#9CA3AF"}
          />
        );
      })}
    </svg>
  );
}

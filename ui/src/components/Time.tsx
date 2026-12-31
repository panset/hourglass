// SPDX-License-Identifier: MIT
import { formatDateTime, formatUtc, localZoneAbbrev } from "../lib/format";

/** The browser's zone abbreviation ("PST"), for a column header: times below are shown in it. */
export function zoneLabel(): string {
  return localZoneAbbrev();
}

/** A timestamp from the API in the browser's local zone; the tooltip gives the UTC value. */
export function Time({ iso }: { iso: string }) {
  return (
    <time dateTime={iso} title={formatUtc(iso)}>
      {formatDateTime(iso)}
    </time>
  );
}

/** "Dec 30, 08:00 PST": the zone is the one in force at that time, so a July time reads PDT also in December. */
export function formatDateTimeZone(iso: string): string {
  const at = new Date(iso);
  return Number.isNaN(at.getTime()) ? "—" : `${formatDateTime(iso)} ${localZoneAbbrev(undefined, at)}`;
}

/** `Time` with its zone, for a time that is not under a header that names the zone. */
export function ZonedTime({ iso }: { iso: string }) {
  return (
    <time dateTime={iso} title={formatUtc(iso)}>
      {formatDateTimeZone(iso)}
    </time>
  );
}

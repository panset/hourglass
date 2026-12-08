// SPDX-License-Identifier: MIT
// Runs a describe block's tests as if the browser were in `zone` (Node reads TZ again when it is assigned).
declare const process: { env: Record<string, string | undefined> };

export function useBrowserZone(zone: string): void {
  const before = process.env.TZ;
  beforeAll(() => {
    process.env.TZ = zone;
  });
  afterAll(() => {
    if (before === undefined) delete process.env.TZ;
    else process.env.TZ = before;
  });
}

// SPDX-License-Identifier: MIT
import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, beforeEach, vi } from "vitest";
import { setCsrfToken, setUnauthorizedHandler } from "../api/client";

// Per-viewer storage (expanded rows, remembered filters) must never carry from one test to the next: the pages read it
// on mount, so a test that toggled a row would change the default for every later test in the file.
const clearStorage = () => {
  try {
    window.localStorage.clear();
    window.sessionStorage.clear();
  } catch {
    // storage unavailable in this environment: nothing to clear
  }
};
beforeEach(clearStorage);

afterEach(() => {
  cleanup();
  clearStorage();
  vi.unstubAllGlobals();
  vi.useRealTimers();
  setCsrfToken(undefined);
  setUnauthorizedHandler(undefined);
});

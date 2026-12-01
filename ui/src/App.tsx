// SPDX-License-Identifier: MIT
import { ErrorBoundary, ToastProvider } from "./components";
import { BrandProvider } from "./shell/brand";
import { Gate } from "./shell/Gate";
import { SessionProvider } from "./shell/session";

/**
 * Providers plus the session gate. The session and the branding load side by side; nothing is drawn
 * until the branding is known. The router is supplied by the caller (BrowserRouter, or MemoryRouter in tests). */
export function App() {
  return (
    <ErrorBoundary>
      <SessionProvider>
        <BrandProvider>
          <ToastProvider>
            <Gate />
          </ToastProvider>
        </BrandProvider>
      </SessionProvider>
    </ErrorBoundary>
  );
}

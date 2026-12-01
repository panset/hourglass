// SPDX-License-Identifier: MIT

/**
 * The built-in mark (the "rack stack": seven bars on a 32-unit grid), drawn in the surrounding
 * text colour. The one copy of the shape in the UI: the small mark beside the product name
 * (BrandMark) and the large one beside the sign-in form both draw this. Decorative, so it is
 * hidden from assistive technology. The same shape is internal/branding/assets/favicon.svg.
 */
export function BuiltInMark({ className, testId }: { className?: string; testId?: string }) {
  return (
    <svg
      className={className}
      data-testid={testId}
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 32 32"
      fill="currentColor"
      aria-hidden="true"
      focusable="false"
    >
      <rect x="4" y="3" width="24" height="2" rx="0.4" />
      <rect x="12" y="7" width="8" height="2" rx="0.4" />
      <rect x="14" y="11" width="4" height="2" rx="0.4" />
      <rect x="15" y="15" width="2" height="2" rx="0.4" />
      <rect x="11" y="19" width="10" height="2" rx="0.4" />
      <rect x="7" y="23" width="18" height="2" rx="0.4" />
      <rect x="4" y="27" width="24" height="2" rx="0.4" />
    </svg>
  );
}

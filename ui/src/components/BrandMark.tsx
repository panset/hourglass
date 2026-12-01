// SPDX-License-Identifier: MIT
import { useBrand } from "../shell/brand";
import { BuiltInMark } from "./BuiltInMark";
import styles from "./BrandMark.module.css";

/**
 * The mark beside the product name. Decorative: it always sits next to the name, so it is hidden
 * from assistive technology.
 *
 * With no custom branding it is the built-in mark (BuiltInMark), drawn in the surrounding text
 * colour and sized to the surrounding font. When the deployment has its own logo (`branding.logo`), that
 * image is shown instead, at the same height (docs/design/branding.md).
 */
export function BrandMark() {
  const { logoUrl } = useBrand();
  if (logoUrl) {
    return <img className={styles.logo} data-testid="brand-mark" src={logoUrl} alt="" aria-hidden="true" />;
  }
  return <BuiltInMark className={styles.mark} testId="brand-mark" />;
}

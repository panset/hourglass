// SPDX-License-Identifier: MIT
import { useState } from "react";
import { BuiltInMark } from "../../components";
import { useMediaQuery } from "../../hooks/useMediaQuery";
import { useBrand } from "../../shell/brand";
import styles from "./SignInArt.module.css";
import { SPLIT_QUERY } from "./SplitPage";

/**
 * The picture beside the sign-in form (docs/design/login-page-ux.md, section 2). Exactly one of:
 * the deployment's sign-in image; else its logo, drawn large in a square; else the built-in mark.
 * Always decorative (the product name is the heading beside it).
 *
 * An operator's image is in the page only while the two-column layout shows, so a narrow screen
 * never downloads it. If it fails to load, the panel stays empty: a rebranded deployment must
 * never fall back to the built-in mark.
 */
export function SignInArt() {
  const brand = useBrand();
  const twoColumns = useMediaQuery(SPLIT_QUERY);
  const [failed, setFailed] = useState<string>();

  const large = brand.loginImageUrl !== null;
  const src = brand.loginImageUrl ?? brand.logoUrl;
  if (src === null) return <BuiltInMark className={styles.mark} testId="sign-in-art" />;
  if (!twoColumns || failed === src) return null;

  // A vector image fills its space; a bitmap is only ever scaled down, never past its own pixels.
  const vector = large ? brand.loginImageIsVector : brand.logoIsVector;
  const className = [vector ? styles.vector : styles.raster, !large && styles.square].filter(Boolean).join(" ");
  return (
    <img
      className={className}
      data-testid="sign-in-art"
      src={src}
      alt=""
      decoding="async"
      onError={() => setFailed(src)}
    />
  );
}

// SPDX-License-Identifier: MIT
import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { getBranding } from "../api/endpoints";

/** What the deployment calls the product, and its logo (docs/design/branding.md). */
export interface Brand {
  name: string;
  /** Where the operator's logo is; null means draw the built-in mark. */
  logoUrl: string | null;
  /** Whether the logo is a vector image, which may be drawn larger than its own size. */
  logoIsVector: boolean;
  /** Where the operator's large sign-in image is; null when none is set. */
  loginImageUrl: string | null;
  loginImageIsVector: boolean;
}

const SVG = "image/svg+xml";

/** The built-in branding: what a server with no `branding` block answers. */
export const DEFAULT_BRAND: Brand = {
  name: "Hourglass",
  logoUrl: null,
  logoIsVector: false,
  loginImageUrl: null,
  loginImageIsVector: false,
};

const BrandContext = createContext<Brand>(DEFAULT_BRAND);

/**
 * Loads GET /api/v1/branding once and holds back everything below it until the answer is in, so no
 * page ever shows the built-in name and then swaps it for the operator's (BRAND-6). It also sets the
 * page title. If the call fails the built-in branding is used: the pages below report the outage.
 */
export function BrandProvider({ children }: { children: ReactNode }) {
  const [brand, setBrand] = useState<Brand>();

  useEffect(() => {
    let live = true;
    getBranding()
      .then(
        (b): Brand => ({
          name: b.name || DEFAULT_BRAND.name,
          logoUrl: b.logo_url ?? null,
          // An API older than v1.5.0 sends neither the types nor the sign-in image: no image, and a bitmap.
          logoIsVector: b.logo_type === SVG,
          loginImageUrl: b.login_image_url ?? null,
          loginImageIsVector: b.login_image_type === SVG,
        }),
      )
      .catch(() => DEFAULT_BRAND)
      .then((b) => {
        if (live) setBrand(b);
      });
    return () => {
      live = false;
    };
  }, []);

  useEffect(() => {
    if (brand) document.title = brand.name;
  }, [brand]);

  if (!brand) return <p className="public-column muted">Loading…</p>;
  return <BrandContext.Provider value={brand}>{children}</BrandContext.Provider>;
}

/** The current branding. Outside a <BrandProvider> (a component rendered alone) it is the built-in one. */
export function useBrand(): Brand {
  return useContext(BrandContext);
}

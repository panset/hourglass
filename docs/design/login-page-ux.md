# UX specification: the split sign-in page

Status: specified 2026-12-01; built and accepted 2026-12-01 (UX acceptance pass against the running build: all 36 checks in §8 pass). For the engineer who builds the sign-in page (`/login`) and for the UX acceptance pass on the build. The name Northwind in the examples is invented.

**What the owner asked for.** "Change the Login page to look like [a well-known social site's sign-in page]: large mark on the right, sign-in controls on the left. When rebranding, the API can take a large image for the right side." The owner named the sides, so the image is on the right. The reference sets the feel (a confident split page, one very large mark, generous space, big type); nothing of that site (name, mark, wording, assets) is used.

**Authority.** On layout, wording, visual treatment and what the right side shows, this document is the authority. Sign-in behaviour does not change: the same controls, labels, errors, routes and API calls as `ui/src/pages/login/index.tsx` today (AUTH-6), with the single wording-free exception in §3.4 (the local button becomes primary when it is the only way in). The branding rules of `docs/design/branding.md` (BRAND-1 to BRAND-6) still hold.

**What the numbers rest on.** Every size in §1 and §2 was measured in a static prototype built from the product's real CSS files (`tokens.css`, `Field`, `Button`, `Alert`, `BrandMark` and `Login` modules) plus the CSS proposed here, rendered in Chromium at 1920 × 1080, 1440 × 900, 1280 × 600, 1200 × 715, 960 × 700, 390 × 844 and 320 × 568. The prototype had no behaviour: statements about focus, screen readers and loading are specification, not observation.

---

## 0. Summary

Two columns from 960 px up: on the left the sign-in controls, in a 400 px block centred inside a column that takes 5/12 of the width (at least 440 px); on the right, 7/12 of the width, a light grey panel the full height of the window that holds one large image, centred and never cropped. Plain Hourglass draws its own seven-bar mark there, very large. A deployment with only a small logo draws that logo large. A deployment with `branding.login_image` draws that image. Below 960 px the page is one column, the right panel is not drawn and the image is not downloaded. The heading is the product name at 40 px.

---

## 1. Layout

### 1.1 Page structure (DOM order is reading order)

```
div.split                      (grid; the page's only top-level element)
├─ main.side                   (the left column; the page's one <main> landmark)
│  └─ div.content              (max 400 px wide, centred in .side)
│     ├─ div.intro
│     │  ├─ h1.title           [BrandMark] {name}
│     │  └─ p.lead             "Sign in to see your setups and tokens."
│     └─ div.controls          alerts, SSO button, divider, local form, note (§3)
└─ div.art  aria-hidden="true" (the right column)
   └─ div.box                  (the drawing box)
      └─ the image (§2)
```

The page no longer uses the shared `.public-column` class; the other public pages keep it (§7). The page has no top bar, as today. All new CSS goes in `Login.module.css`, with the tokens of §1.4 in `tokens.css`. No inline styles (the content security policy has `style-src 'self'`).

### 1.2 Breakpoints

| Viewport width | Columns | Left padding (top, sides, bottom) | Heading size | Right panel |
| --- | --- | --- | --- | --- |
| < 480 px | one | 32 px, 16 px, 32 px | 30 px (`--fs-30`) | not drawn, image not loaded |
| 480 to 959 px | one | 48 px, 24 px, 48 px | 40 px (`--fs-40`) | not drawn, image not loaded |
| ≥ 960 px | two | `clamp(48px, 16vh, 160px)`, 40 px, 48 px | 40 px | drawn |

There is no breakpoint above 960 px; the columns and the image scale continuously and stop growing at the caps below.

### 1.3 Two-column layout (≥ 960 px)

- `.split`: `display: grid; grid-template-columns: minmax(440px, 5fr) minmax(0, 7fr); min-height: 100vh; min-height: 100dvh;` (the second declaration wins where `dvh` is supported, so a phone browser's toolbar does not hide the bottom).
- Left column `.side`: background `--color-bg` (white). Its `.content` block is `width: 100%; max-width: 400px; margin: 0 auto`, so it is centred horizontally in the column.
- **Vertical placement: top-anchored, not centred.** `.content` starts `clamp(48px, 16vh, 160px)` below the top of the window. With every control present that puts the block slightly above the middle (the optical centre) on common screens, and, unlike true centring, nothing above the controls moves when the sign-in options finish loading or an error appears: new content only grows downward.
- Right column `.art`: `position: sticky; top: 0; height: 100vh; height: 100dvh;` so it always fills the window, even when the left column is taller than the window and the page scrolls (§4). Background `--color-panel` (`#F4F4F4`), and a 1 px left border `--color-row-rule` (`#E6E6E6`), so the split reads even when the image is small or pale.
- `.art` padding (all four sides): `clamp(32px, 6vw, 96px)`.
- Drawing box `.box`: `width: min(100%, 800px); height: min(100%, 720px)`, centred in `.art` (`display: flex; align-items: center; justify-content: center` on both). It is a size container (`container-type: size`) so the built-in mark can be sized from it (§2.3).

Measured in the prototype:

| Viewport | Left column | Content block x, y | Right column | Drawing box | Built-in mark |
| --- | --- | --- | --- | --- | --- |
| 960 × 700 | 440 px | 40, 112 (width 360) | 520 px | 404 × 585 | 242 px |
| 1200 × 715 | 500 px | 50, 114 | 700 px | 555 × 571 | 333 px |
| 1280 × 600 | 533 px | 67, 96 | 747 px | 592 × 446 | 268 px |
| 1440 × 900 | 600 px | 100, 144 | 840 px | 666 × 720 | 400 px |
| 1920 × 1080 | 800 px | 200, 160 | 1120 px | 800 × 720 | 432 px |

At 960 px the left column is its 440 px minimum and the content block is 360 px wide (440 − 2 × 40). That is the narrowest the form gets in two-column mode and it fits.

### 1.4 New tokens

| Token | Value | Why |
| --- | --- | --- |
| `--fs-40` | `40px` | The sign-in heading. The scale stops at 30 px; the page's character is big type, and 40 px is the largest size at which a 40-character product name still fits in three lines of a 400 px block. |
| `--login-art-max-w` | `800px` | Widest the image is ever drawn. Past this, on very wide screens, a photo would dominate the page and a soft raster would show its softness. |
| `--login-art-max-h` | `720px` | Tallest the image is ever drawn, for the same reason. |
| `--login-mark-max` | `440px` | Largest the built-in mark (or a small logo, §2.4) is drawn. |

The 960 px breakpoint cannot be a custom property (media queries do not read them); write it as a literal and name it in a comment: `/* --login-split: 960px */`.

---

## 2. The right side

### 2.1 Which picture is drawn

Exactly one of these, in this order:

1. **`login_image_url` is set** (the operator configured `branding.login_image`): that image, fitted as in §2.2.
2. **Otherwise, `logo_url` is set** (the operator configured only the small logo): that logo, drawn large as in §2.4.
3. **Otherwise**: the built-in mark, as in §2.3.

When the branding call failed, the UI is already on the built-in branding (BRAND-6 fallback), so case 3 applies.

If the chosen image fails to load (`onError`: a 404 from an older API in split mode, a network fault), the `<img>` is removed and the panel shows its background only. It does **not** fall back to the built-in mark: an operator's picture is never replaced by the Hourglass mark. (A deployment that sets only `name`, or `name` and `login_image` without `logo`, does show the built-in mark beside its name, and large in the panel when it has no `login_image`: that is BRAND-2, each setting independent. See decision 10.)

### 2.2 The operator's large image (`branding.login_image`)

- One `<img src={login_image_url} alt="" decoding="async">` inside `.box`. No fade or other transition when it arrives.
- **Fit: contain, never cover.** The whole image is always visible; nothing is cropped, nothing is stretched. Cover would cut the edges off a logo or a lettered illustration, which is what operators most often upload, and they would have no way to know what would be cut at which window size. There is therefore no focal point and no safe area to respect inside the image.
- **Vector (SVG)**: `width: 100%; height: 100%; object-fit: contain`. It fills the drawing box in its limiting direction.
- **Raster (PNG, JPEG, WebP)**: `width: auto; height: auto; max-width: 100%; max-height: 100%`. It is scaled down to fit the box and **never enlarged beyond its own pixel size** (1 image pixel = at most 1 CSS px). A small raster is drawn small and sharp, centred, instead of large and blurred.
- The image is centred horizontally and vertically in the box. The panel colour shows around it and through any transparency.
- No radius, border or shadow on the image (a transparent logo would get a visible box).

Which of the two rules applies is decided by the image's media type, which the UI needs from the API (see "Requests to engineering"). Until that field exists, treat every image as raster: an SVG with a `viewBox` and no `width`/`height` of its own then still fills the box (checked in Chromium: 547 × 547 at 1200 × 715), and one with a small fixed size (for example `width="100"`) is drawn at that size, small but not broken.

What this gives for typical uploads (prototype, 1200 × 715 unless noted):

| Upload | Drawn |
| --- | --- |
| Square SVG logo | 555 × 555, filling the box width |
| 1600 × 1000 photo, 1440 × 900 window | 666 × 416, full box width, grey above and below |
| 900 × 1400 tall illustration | 367 × 571, full box height, grey to the sides |
| 64 × 64 PNG | 64 × 64, centred |
| Transparent PNG | Its shape on the grey panel |

### 2.3 Plain Hourglass: the built-in mark

- The seven-bar mark of `BrandMark.tsx` (same `viewBox="0 0 32 32"` and rectangles), as an inline SVG, filled with `currentColor` = `--color-text` (`#1A1A1A`) on the grey panel.
- Size: a square of `min(60cqmin, var(--login-mark-max))`, that is 60 % of the drawing box's shorter side, at most 440 px. Write `width: 320px; height: 320px` first as the fallback for a browser without container units.
- Centred in the box. Decorative (`aria-hidden="true"`, `focusable="false"`).
- Reuse the shape, not the component: `BrandMark` draws the operator's logo when one is set, which is case 2. Extract the seven `<rect>`s into one shared constant or a `BuiltInMark` component that both use, so the shape has one copy.

### 2.4 Only the small logo is set

The operator's `branding.logo`, drawn in the same square as the built-in mark (`min(60cqmin, 440px)`, centred):

- SVG: fills the square (`object-fit: contain`).
- Raster: fits inside the square and is not enlarged beyond its pixel size, as in §2.2.

A 100 × 100 SVG logo is therefore drawn at 333 px at 1200 × 715; a 64 × 64 PNG at 64 px, like an app's splash screen. That small case looks deliberate on the grey panel; enlarging a 64 px raster five times would look broken. §6 tells operators how to get a large logo there (an SVG logo, or a `login_image`).

### 2.5 Below 960 px

`.art` is `display: none`, and the `<img>` is **not rendered at all** (so phones do not download it): the page renders it only while `window.matchMedia("(min-width: 960px)")` matches, listening for changes, so widening the window shows it and narrowing removes it. The built-in mark may stay in the DOM (it costs nothing). The brand on a narrow screen is the heading: the small mark (or logo) and the name.

---

## 3. The left side

### 3.1 The intro, every state

1. **Heading `h1.title`**: `<BrandMark />` then `{name}`, as today. 40 px (30 px below 480 px), weight 600, `line-height: 1.2`, `overflow-wrap: anywhere` (a 40-character name with no spaces must wrap, not overflow). The mark keeps its current rules: 1 em high, 0.4 em gap, a logo at most 8 em wide. It is the page's only `h1`, and its accessible name is the product name alone ("Hourglass", "Northwind"), as today's tests expect.
2. 12 px gap.
3. **Lead `p.lead`**: "Sign in to see your setups and tokens." Unchanged words; now 18 px (`--fs-18`), `--color-text`, not muted, `margin: 0`. At the larger size it is the page's second line of big type and does not need to be grey to rank below the heading.
4. 40 px gap between the intro and the controls.

The small mark stays beside the name at every width, including when the panel shows the same mark large: the heading is the one lockup that is the same on every screen size and on every page that names the product.

### 3.2 The controls, top to bottom

`div.controls` is a flex column with a 24 px gap. In it, in this order, each only when its condition holds (the conditions are today's):

| # | Element | Shown when | Look |
| --- | --- | --- | --- |
| a | Error alert: the `auth_error` text (today's `OIDC_ERRORS` words, or "Sign-in failed ({code})." for an unknown code) | `?auth_error=` is in the URL | `Alert tone="error"` |
| b | Error alert: "Could not load the sign-in options: {message}" | the methods call failed | `Alert tone="error"` |
| c | "Loading sign-in options…" | the methods call is in flight | muted 14 px paragraph, `margin: 0` |
| d | "Sign in with SSO" | OIDC is available | `LinkButton variant="primary" block`, 44 px high, to `/auth/oidc/start` |
| e | Divider "Local administrator" | SSO and the local form are both shown | today's divider: 12 px muted label between 1 px `--color-border` rules |
| f | Local form | the local form is available, or the methods call failed | below |
| g | Info alert: "No sign-in method is configured." | the methods call succeeded with neither method | `Alert` (info) |

The local form (f) is today's: a flex column, 16 px gap, full width of the content block.

1. "Username" field, prefilled `admin`, `autoComplete="username"`.
2. "Password" field, `type="password"`, `autoComplete="current-password"`.
3. The wrong-password error alert (the API's message), only after a failed attempt, between the password field and the button, as today.
4. Button "Sign in as admin", full width, 44 px. Disabled while the request is in flight. Variant: see §3.4.
5. The note, 12 px muted: "The local form is only for the built-in admin account. Everyone else uses SSO. First local sign-in forces a password change." Unchanged words. `margin: 0`.

### 3.3 The page's states

| State | Controls block shows |
| --- | --- |
| Options loading | c only |
| SSO only | d |
| Local only | f, with the button primary |
| Both | d, e, f, with the local button secondary |
| Neither | g |
| Error back from SSO (`?auth_error=`) | a above whatever the options give (usually d, e, f) |
| Wrong password | as before the attempt, plus the alert inside the form (f.3) |
| Options failed to load | b, then f (button primary) |

In every state the intro does not move and the right panel does not change.

### 3.4 The one change of emphasis

When the SSO button is not shown (local only, or the options failed to load), "Sign in as admin" is `variant="primary"`; when SSO is shown it stays secondary, as today. A page whose only way in is drawn as a secondary button looks like it is missing its main action. When both are shown, SSO is the way for everyone and stays the one blue button. No label, route or behaviour changes.

---

## 4. Narrow screens and short windows

- **Below 960 px**: one column. `.content` is centred, at most 400 px wide, with the padding of §1.2. No image, no panel, no reserved space for one. The page scrolls as a normal document; nothing is fixed or sticky.
- **At 320 px**: 288 px content width. The 40-character case "Northwind Research Laboratories" at 30 px wraps to three lines, the lead to two, and all controls are full width; no horizontal scroll (prototype: `scrollWidth` 320).
- **Short and wide (≥ 960 px wide, shorter than the left column, for example 1280 × 600 or a laptop at 125 % zoom)**: the page scrolls; the left column scrolls with it and the right panel stays put (sticky), always the window's height, image still centred in it. The left column's padding shrinks with the height (16vh, never below 48 px), so at 600 px the block starts 96 px down and the page scrolls by about 100 px.
- **Landscape phones** (for example 844 × 390) are below 960 px and get the one-column page.
- **Zoom**: at 200 % on a 1280 px window the layout width is 640 px and the page is one column. Text zoom up to 200 % (text only) wraps inside the 400 px block.

---

## 5. Accessibility

- **Landmarks and headings**: the left column is the page's `<main>`. One `h1`, the product name. The right panel is `aria-hidden="true"` and holds nothing focusable, so assistive technology sees the same page as today, and the reading order is the DOM order of §1.1.
- **The image's text alternative**: `alt=""` on every right-side image, built-in, logo or `login_image`. It is decoration: the product name it would describe is the heading a line away, and operators have no setting for alternative text (an alt that only repeats the name makes a screen reader say it twice). The built-in SVG has `aria-hidden="true"` and `focusable="false"`.
- **Focus order** (Tab), in the "Both" state: Sign in with SSO → Username → Password → Sign in as admin. Nothing in the intro or the panel is focusable. Focus rings are the global 2 px `--color-accent` outline with a 2 px offset; they must not be clipped (no `overflow: hidden` on `.side`, `.content` or `.controls`).
- **Keyboard**: Enter in either field submits the form (it is a real `<form>`); the SSO link opens on Enter. No traps, no shortcuts.
- **Announcements**: error alerts keep `role="alert"`; the "No sign-in method" alert keeps `role="status"`. Unchanged.
- **Autofocus**: none, as today (the page can be reached with a `?auth_error=` and the alert must be read first).
- **Contrast** (on white unless noted): heading and lead `#1A1A1A` 17.4:1; muted text (divider label, loading line, note) `#5C5C5C` 6.7:1; white on the blue primary button 6.7:1; control borders `#8A8A8A` 3.5:1 (non-text, needs 3:1); built-in mark `#1A1A1A` on `#F4F4F4` 15.8:1 (decorative, no requirement). The panel's grey against the white column is decorative.
- **Motion**: none is added. No fade-in, no parallax, no animation; nothing to honour under `prefers-reduced-motion`.
- **Touch targets**: every control is 44 px high and full width.

---

## 6. Guidance for operators

The text below is written to be pasted into the "Branding" section of `docs/deploying.md`, after the table. The table there also gains a row:

| `login_image` | The sign-in page, to the right of the sign-in form, on screens at least 960 px wide | One large image: SVG, PNG, JPEG or WebP, at most 1 MiB. See "The sign-in image" |

> ### The sign-in image
>
> `branding.login_image` (`HOURGLASS_BRANDING_LOGIN_IMAGE`) is a large picture shown to the right of the sign-in form. Without it, the sign-in page shows your `logo` there, drawn large, or the Hourglass mark when you set no logo.
>
> **Where it shows.** Only on the sign-in page, and only on screens at least 960 px wide. Phones and narrow windows do not show or download it, so do not put anything in it that people need.
>
> **How it is drawn.** On a light grey panel (`#F4F4F4`), centred, in a space that grows with the window up to 800 × 720 px and leaves at least 32 px of grey around it. The whole image is always visible: it is never cropped or stretched, only scaled down to fit. A raster image (PNG, JPEG, WebP) is never enlarged past its own size, so a small one is drawn small. An SVG is scaled to fill the space.
>
> **What to supply.**
>
> - **Shape**: anything from a square to a 3:2 landscape works best. A very wide or very tall image is drawn small in its other direction.
> - **Size**: an SVG, or a raster at least 1600 px on its longer side so it stays sharp on high-density screens.
> - **Format**: SVG for a logo or a flat illustration (it must have a `viewBox`); JPEG or WebP for a photo; PNG for flat artwork that needs transparency. A photo saved as PNG is usually over the 1 MiB limit: save it as JPEG or WebP.
> - **File size**: at most 1 MiB; under 500 KB is plenty. A larger file stops the start, like the other branding files.
> - **Background**: transparent areas show the light grey panel. A logo exported on a white background shows as a white rectangle on the grey: export it with a transparent background instead. A white or very light mark on a transparent background is invisible on this panel. There is no dark version.
> - **Margin**: nothing is cropped, so you need no safe area. If a logo looks too big, add transparent space around it in the file.
> - **No text that matters**: the image is hidden from screen readers and not shown on phones. The product name is already printed beside it.
>
> **Your logo alone.** If you set `logo` and not `login_image`, the logo is drawn in a square of up to 440 px on that panel. An SVG logo fills the square; a small PNG stays at its own size. For a large mark there, set an SVG `logo` or a `login_image`.

---

## 7. The other public pages

| Page | Recommendation | Why |
| --- | --- | --- |
| Change password (`/change-password`) | **Later, soon.** A small follow-up once this build is accepted. | It is the screen the local admin sees the moment after a first sign-in. Going from the split page to the narrow centred column feels like leaving the product. It is the same kind of form (three fields, two buttons) and fits the left column unchanged. Not now, because this build should prove the layout and the operator images on one page first, and its acceptance is easier to review alone. |
| Not authorized (`/unauthorized`) | **Later, with change password.** | A signed-in person with no role lands here straight from SSO, the flip side of the sign-in page; the brand panel would make the dead end look like the same product. The content (a sentence and a Sign out button) fits the left column. |
| Session error (in `Gate.tsx`) | **Never.** | It is shown when the API cannot be reached, so the branding and the image probably failed too; a bare page with one error and a Retry button is the honest shape for it, and it must not depend on anything that might be down. |

To make the follow-up a small change, build the split as two pieces inside `ui/src/pages/login/` that a later change can move to `ui/src/shell/`: the layout (`.split`, `.side`, `.content`, `.art`) and the right-side picture (§2.1 to §2.5). This is a suggestion for structure, not a requirement of this build.

---

## 8. Acceptance checklist

Screenshots at 1200 × 715 and 390 × 844 unless the item says otherwise. "Plain" means no `branding` setting; "Northwind" means `name: Northwind` with the files the item names.

**Layout**

1. Plain, Both state, 1200 × 715: two columns; the white left column is 500 px wide and the grey right panel 700 px, separated by a 1 px light rule; no top bar.
2. The left content block is 400 px wide, starts 50 px from the left edge and about 114 px from the top.
3. 1920 × 1080: left column 800 px, content block centred in it at x = 200; the drawing box is 800 × 720, centred in the panel.
4. 960 × 700: still two columns; left column 440 px; the form 360 px wide, nothing clipped.
5. 959 px wide: one column, no grey panel, and the network panel shows no request to `/api/v1/branding/login-image`.
6. The heading is the product name at 40 px, weight 600, with the small mark (or Northwind logo) before it; at 480 px and wider it is 40 px; at 390 px and 320 px it is 30 px.
7. The lead reads "Sign in to see your setups and tokens." in the text colour at 18 px, 12 px below the heading; the first control is 40 px below the lead.
8. Controls are 24 px apart; form fields 16 px apart; all controls and buttons are 44 px high and the full width of the block.
9. Moving between states (loading → loaded, adding an error) never moves the heading or the lead.
10. 1280 × 600 with the wrong-password error: the page scrolls, the grey panel stays fixed at the window's height while scrolling, and the image stays centred in it.
11. 320 × 568, name "Northwind Research Laboratories": the name wraps to three lines, nothing overflows, no horizontal scroll.

**Right side**

12. Plain: the panel shows the seven-bar mark in near-black, centred, 333 px square at 1200 × 715 and 432 px at 1920 × 1080; no other content in the panel.
13. Northwind with an SVG `logo` and no `login_image`: the panel shows that logo, centred, in a 333 px square at 1200 × 715; the Hourglass mark appears nowhere on the page.
14. Northwind with a 64 × 64 PNG `logo` and no `login_image`: the logo is drawn at 64 × 64, sharp, centred.
15. Northwind `login_image` = 1600 × 1000 JPEG, 1440 × 900: drawn 666 × 416, whole image visible, grey above and below, no border, radius or shadow.
16. Northwind `login_image` = 900 × 1400 PNG, 1200 × 715: drawn 367 × 571, whole image visible, grey on both sides.
17. Northwind `login_image` = square SVG, 1200 × 715: drawn 555 × 555, crisp.
18. A transparent PNG `login_image` shows the grey panel through its transparent areas.
19. A `login_image` smaller than the box (for example 300 × 200 PNG) is drawn at 300 × 200, not enlarged.
20. With the image request blocked (devtools), the panel is plain grey: no broken-image icon, no Hourglass mark, no layout change.
21. Reloading with a slow network (devtools "Slow 3G"): the controls appear first; when the image arrives nothing on the page moves, and it appears without animation.
22. With a `login_image` set, the small logo (or built-in mark) still sits beside the name in the heading.

**Left side and states**

23. Both: SSO (blue, full width), the "Local administrator" divider, Username (prefilled `admin`), Password, "Sign in as admin" (white with a grey border), the note; in that order.
24. SSO only: only the blue SSO button under the lead; no divider, no form.
25. Local only: no SSO button, no divider; "Sign in as admin" is blue (primary).
26. Neither: only the grey info alert "No sign-in method is configured."
27. `/login?auth_error=forbidden`: the red alert "Single sign-on was refused." is the first control, above the SSO button.
28. Wrong password: the red alert with the API's message sits between the Password field and the button; the fields keep their values.
29. Options fail to load: the red alert "Could not load the sign-in options: …", then the local form with a blue button.
30. While loading: the muted line "Loading sign-in options…" sits where the controls go.
31. Every label, button text, error and note matches today's page word for word; SSO still goes to `/auth/oidc/start`; the local form still posts to `/auth/local`; the existing tests in `login.test.tsx`, `brand.test.tsx` and `Gate.test.tsx` pass unchanged.

**Accessibility**

32. With the keyboard only, Tab from the address bar goes SSO → Username → Password → Sign in as admin, each with a visible, unclipped blue focus ring; Enter in Password submits.
33. A screen reader's landmarks list shows one main region; its headings list shows one level-1 heading, the product name; the right panel and its image are not announced.
34. At 1280 px and 200 % browser zoom the page is one column with no horizontal scroll.
35. No element animates on load or on state change.

**Operators**

36. `docs/deploying.md` has the `login_image` row and the "The sign-in image" text of §6.

---

## Requests to engineering

1. **The image's type in `GET /api/v1/branding`.** Add `login_image_type` and `logo_type`: the media type of the operator's file (`image/svg+xml`, `image/png`, `image/jpeg`, `image/webp`), null when the matching URL is null. The server knows it already (it serves it as `Content-Type`). The UI needs it before the image loads to choose fill-the-box (vector) or never-enlarge (raster) (§2.2, §2.4); an `<img>` cannot tell reliably. A missing field is treated as raster.
2. **Keep the 1 MiB limit for `login_image`.** It is enough: an SVG is a few kilobytes and a 1600 px JPEG or WebP is 200 to 600 KB. A larger limit mostly admits photos saved as PNG, which every desktop sign-in would then download. Because the limit stops the start, make its error for this setting say what to do: "branding.login_image: the file is 2.4 MiB, the limit is 1 MiB; save a photo as JPEG or WebP".
3. **SVG without a `viewBox`.** Such an SVG cannot scale in an `<img>`. Log a warning at start for `branding.login_image` (and `branding.logo`) when the root `<svg>` has no `viewBox`; do not refuse it.
4. **No other API change.** No alt text setting, no fit setting, no background colour setting, no second image for phones (see the decisions below).

---

## Decisions for the owner

The build proceeds on the defaults; each can be overruled without touching the rest.

1. **The image is never cropped (contain, not cover).** A photo meant to bleed to the edges is shown framed on grey. Default: contain only. A later `branding.login_image_fit: cover` is possible but needs a focal-point rule and operator guidance about what gets cut.
2. **The panel is light grey `#F4F4F4` for every deployment.** A white or light logo on a transparent background disappears on it, and there is no operator setting for the panel colour. Default: fixed grey; a `branding.login_background` colour can come later if an operator needs it.
3. **No image on screens below 960 px**, and it is not downloaded there. The owner might want the brand image on phones too. Default: hidden; the heading's small mark and name carry the brand.
4. **The small mark stays beside the name even when the panel shows the same mark large.** Default: keep it, so the heading is one lockup on every screen and every page.
5. **"Sign in as admin" becomes primary when it is the only way in** (no SSO, or the options failed to load). Default: yes (§3.4).
6. **A small raster logo is drawn at its own size in the panel**, not enlarged, so a 64 px PNG logo is a small centred icon. Default: never enlarge rasters.
7. **The right-side image has no text alternative** (`alt=""`). Default: decorative, because the name is the heading and operators set no alt text.
8. **The content is anchored near the top (16 % of the window height), not exactly centred.** Default: top-anchored, so nothing jumps when the options load or an error appears.
9. **Change password and Not authorized adopt the layout later, Session error never** (§7). Default: sign-in page only in this build.
10. **A custom name with no custom logo keeps the Hourglass mark**, beside the name in the heading and, when there is no `login_image`, large in the panel. Seen in the build: "Northwind" with the seven-bar mark beside it, next to Northwind's own sign-in image, reads as two brands. Default: keep it, as BRAND-2 does on every page, and tell operators to set a `logo` whenever they set a `name`. The alternative, showing no mark at all when the name is custom and the logo is not, would be a branding rule for every page (the top bar too), not a change to this one.

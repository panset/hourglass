# Design: configurable branding

Status: implemented 2026-12-01 (D102). Owner-directed: a customer wants to run the product for its own users under its own name, with its own logo and icons. The name Northwind in the examples and tests is invented.

## Goal

A deployment can show its own product name, logo, browser tab icon and home-screen icon. It is set in the config file or the environment and applied at start. With nothing set, the product is Hourglass with the built-in icon set (D68), exactly as before.

Only what a person sees in the browser is replaced. These keep their names in every deployment, because scripts, dashboards and integrations depend on them: the binaries (`hourglassd`, `hourglass-ui`), the `HOURGLASS_*` environment variables, the default database file name, the session cookie, the Prometheus metric names, the webhook headers (`X-Hourglass-Event`, `X-Hourglass-Signature`), the log lines and the title of `api/openapi.yaml`.

## Requirements

| Id | Requirement |
| --- | --- |
| BRAND-1 | With no `branding` setting the name is `Hourglass`, the UI draws the built-in mark, and the icons are the built-in set. An upgraded installation looks the same with no configuration change. |
| BRAND-2 | The `branding` block has four optional settings, each also an environment variable: `name`, `logo`, `favicon`, `apple_touch_icon`. Each one replaces only its own part; an empty one keeps the built-in value. The name is one line of printable text, at most 40 characters. The three others are paths of image files, read once at start. A file that is missing, empty, larger than 1 MiB, of a format the setting does not accept, or not the format its extension says stops the start before the database is opened. |
| BRAND-3 | `GET /api/v1/branding` returns the name and `logo_url`: the address of the operator's logo, or null when none is set. |
| BRAND-4 | `GET /api/v1/branding/logo`, `/favicon`, `/favicon-scalable` and `/apple-touch-icon` serve the image, built-in or the operator's, with its real `Content-Type`. A custom `favicon` is served on both tab icon routes. The images carry an `ETag` and `Cache-Control: no-cache`, so a browser keeps them and revalidates; this is the one exception to `no-store` under `/api/`. They are served with a content security policy that stops an image opened as a page from running script. |
| BRAND-5 | The five routes are public and answer every caller the same way. They hold the name and the images and nothing else. |
| BRAND-6 | The UI takes the name, the logo and the page title from `GET /api/v1/branding` and the icons from the image routes. Nothing in the static page names the product, and no page is drawn before the branding is known, so a rebranded deployment never shows the built-in name first. |
| BRAND-7 | (v1.5.0) A fifth optional setting, `login_image`, is the large picture beside the sign-in form. `GET /api/v1/branding` gains `login_image_url`, and `logo_type` and `login_image_type`: the media type of each operator file, null with its address. `GET /api/v1/branding/login-image` serves the file like the other image routes. An SVG logo or sign-in image with no `viewBox` on its root is accepted with a warning at start. What the sign-in page draws, and where, is specified in [login-page-ux.md](login-page-ux.md). |

## Configuration

| File key | Environment variable | Accepts | Replaces |
| --- | --- | --- | --- |
| `branding.name` | `HOURGLASS_BRANDING_NAME` | Text, at most 40 characters | The name in the page title, the top bar, the sign-in, change-password and not-authorized pages, and the sentences that name the product |
| `branding.logo` | `HOURGLASS_BRANDING_LOGO` | `.svg`, `.png`, `.jpg`, `.jpeg`, `.webp` | The mark beside the name |
| `branding.favicon` | `HOURGLASS_BRANDING_FAVICON` | `.ico`, `.png`, `.svg` | The browser tab icon |
| `branding.apple_touch_icon` | `HOURGLASS_BRANDING_APPLE_TOUCH_ICON` | `.png` (180 × 180) | The icon a phone or tablet uses on its home screen |
| `branding.login_image` | `HOURGLASS_BRANDING_LOGIN_IMAGE` | `.svg`, `.png`, `.jpg`, `.jpeg`, `.webp` | The large picture beside the sign-in form (v1.5.0); without it the logo is drawn there, or the built-in mark |

The settings are in the API server's configuration only. In split mode the UI container needs nothing: it proxies `/api/` to the API, which serves the branding.

## Why it is built this way

**The branding goes through the API, not through the static files.** UI-2 makes `api/openapi.yaml` the UI's only interface to the backend and forbids the Go service from rendering pages, and UI-7 forbids Go from knowing the UI's files. So the Go side does not rewrite `index.html` and does not overlay files on the UI's directory. One setting in one place then covers bundled mode, split mode and a replacement UI.

**The icons are served by the API, and the built-in ones moved there.** The page's icon links are static HTML and are read before any script runs, and some browsers do not pick up an icon link that a script changes later. So `index.html` links the API's icon routes, and the API answers with the built-in or the custom file. The built-in files moved from `ui/public/` to `internal/branding/assets/` so there is one copy.

**One `favicon` setting fills both tab icon routes.** The page links two tab icons (D68): one every browser can show, and a vector one that browsers prefer when they can draw it. If a custom icon replaced only the first, most browsers would still show the built-in vector icon. The second link says `type="image/svg+xml"` while a custom PNG or ICO may be served there; browsers decode an icon by its `Content-Type`, and one that does not draw vector icons skips that link and uses the first, which is the same file.

**The static page has a neutral title.** `index.html` says `Loading…` until the app sets the title from the API. With `Hourglass` there, a rebranded deployment would show the built-in name in the tab on every load, and in link previews, which read the static page.

**The settings are independent.** A deployment that sets only `name` keeps the built-in mark and icons. That is the least surprising rule, and the start-up log line `custom branding` says which parts are custom.

**Config file, not the admin UI.** Branding is set by whoever deploys the product, once, and needs files on disk. The admin settings in the database are for what an admin tunes while it runs.

**Nothing about the branding is stored.** It is read from the configuration and the files at every start and is not written to the database. So a restart or an upgrade cannot lose or change it as long as the configuration and the files are kept, and there is nothing to migrate. `TestBRAND2_BrandingSurvivesAnUpgradeAndARestart` starts the current code on the database release v1.1.0 wrote, with a branding block, checks the operator's name and images, restarts, checks that every answer and every `ETag` is the same, and checks that no table holds the name or a file path.

## Limits

- The logo is drawn at the height of the text beside it (about 18 px in the top bar) and at most eight times as wide. A simple mark works; a detailed or very wide logo does not.
- Browsers that cannot draw SVG tab icons show nothing for an SVG `favicon`. Use `.ico` or `.png` for the widest support.
- A change needs a restart. Browsers revalidate the images on each load, so users see the new ones on their next page load; a browser's own tab icon cache can lag behind.
- The built-in mark follows the text colour. A custom logo is an image and does not.
- When the branding call fails (the API is unreachable), the UI falls back to the built-in name on the error page it then shows.
- A release older than this feature refuses a config file with a `branding` block (an unknown key is an error). Before rolling back, remove the block or use only the environment variables, which an older release ignores.
- A UI container newer than its API (split mode, during a rolling upgrade) gets a 404 for the branding and icon routes: it shows the built-in name and no tab icon until the API is upgraded too. Upgrade the API first.

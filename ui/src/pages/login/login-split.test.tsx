// SPDX-License-Identifier: MIT
// The split sign-in page (docs/design/login-page-ux.md): what the right side shows, when the image
// is in the page at all, and the page's structure. The sign-in behaviour itself is login.test.tsx.
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { vi } from "vitest";
import { App } from "../../App";
import { errorResponse, mockApi } from "../../test/mockApi";

const noSession = { "GET /api/v1/session": () => errorResponse(401, "unauthenticated", "sign in required") };
const both = { "GET /api/v1/auth/methods": { oidc: true, local: true } };
const plain = { name: "Hourglass", logo_url: null, logo_type: null, login_image_url: null, login_image_type: null };
const northwind = { ...plain, name: "Northwind" };
const LOGO = "/api/v1/branding/logo";
const HERO = "/api/v1/branding/login-image";

/** Stubs window.matchMedia for the two-column query and returns a way to change the answer. */
function viewport(twoColumns: boolean) {
  let matches = twoColumns;
  const listeners = new Set<() => void>();
  vi.stubGlobal(
    "matchMedia",
    vi.fn((query: string) => ({
      media: query,
      get matches() {
        return query === "(min-width: 960px)" ? matches : false;
      },
      addEventListener: (_: string, fn: () => void) => listeners.add(fn),
      removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
    })),
  );
  return (next: boolean) => {
    matches = next;
    act(() => listeners.forEach((fn) => fn()));
  };
}

async function renderLogin(branding: unknown, methods: Record<string, unknown> = both) {
  mockApi({ ...noSession, ...methods, "GET /api/v1/branding": branding });
  render(
    <MemoryRouter initialEntries={["/login"]}>
      <App />
    </MemoryRouter>,
  );
  await screen.findByRole("heading", { level: 1 });
  // The sign-in options have loaded too, so later queries see the final page.
  if (methods === both) await screen.findByRole("link", { name: "Sign in with SSO" });
}

const art = () => screen.queryByTestId("sign-in-art");

describe("UI-24 the split sign-in page: the right side", () => {
  it("plain Hourglass draws the built-in mark large, and no image", async () => {
    viewport(true);
    await renderLogin(plain);
    const mark = art()!;
    expect(mark.tagName.toLowerCase()).toBe("svg");
    expect(mark.querySelectorAll("rect")).toHaveLength(7);
    expect(mark).toHaveAttribute("aria-hidden", "true");
    expect(document.querySelector("img")).toBeNull();
  });

  it("the built-in mark is the same shape as the small one beside the name", async () => {
    viewport(true);
    await renderLogin(plain);
    const rects = (el: Element) => [...el.querySelectorAll("rect")].map((r) => r.outerHTML).join("");
    expect(rects(art()!)).toBe(rects(screen.getByTestId("brand-mark")));
  });

  it("a sign-in image is drawn whole: a bitmap is never enlarged, a vector fills the box", async () => {
    viewport(true);
    await renderLogin({ ...northwind, logo_url: LOGO, logo_type: "image/svg+xml", login_image_url: HERO, login_image_type: "image/jpeg" });
    const img = art()!;
    expect(img.tagName.toLowerCase()).toBe("img");
    expect(img).toHaveAttribute("src", HERO);
    expect(img.className).toMatch(/raster/);
    expect(img.className).not.toMatch(/vector|square/);
    // Decorative: the product name is the heading beside it.
    expect(img).toHaveAttribute("alt", "");
    // The small logo still sits beside the name.
    expect(screen.getByTestId("brand-mark")).toHaveAttribute("src", LOGO);
  });

  it("a vector sign-in image fills the box", async () => {
    viewport(true);
    await renderLogin({ ...northwind, login_image_url: HERO, login_image_type: "image/svg+xml" });
    expect(art()!.className).toMatch(/vector/);
    expect(art()!.className).not.toMatch(/raster|square/);
  });

  it("with only a logo, the logo is drawn large in the mark's square, and the built-in mark appears nowhere", async () => {
    viewport(true);
    await renderLogin({ ...northwind, logo_url: LOGO, logo_type: "image/svg+xml" });
    const img = art()!;
    expect(img).toHaveAttribute("src", LOGO);
    expect(img.className).toMatch(/vector/);
    expect(img.className).toMatch(/square/);
    expect(document.querySelector("svg")).toBeNull();
  });

  it("a bitmap logo standing in is not enlarged either", async () => {
    viewport(true);
    await renderLogin({ ...northwind, logo_url: LOGO, logo_type: "image/png" });
    expect(art()!.className).toMatch(/raster/);
    expect(art()!.className).toMatch(/square/);
  });

  it("an answer from an API without the type fields is treated as a bitmap", async () => {
    viewport(true);
    await renderLogin({ name: "Northwind", logo_url: null, login_image_url: HERO });
    expect(art()!.className).toMatch(/raster/);
  });

  it("an image that fails to load leaves the panel empty: no broken image, never the built-in mark", async () => {
    viewport(true);
    await renderLogin({ ...northwind, logo_url: LOGO, logo_type: "image/png", login_image_url: HERO, login_image_type: "image/png" });
    fireEvent.error(art()!);
    // Not the logo in its place either: the panel shows its background only.
    expect(art()).toBeNull();
    expect(document.querySelector("svg")).toBeNull();
    // The sign-in controls are untouched.
    expect(screen.getByRole("link", { name: "Sign in with SSO" })).toBeInTheDocument();
  });
});

describe("UI-25 the split sign-in page: narrow screens", () => {
  it("below 960 px the operator's image is not in the page, so it is not downloaded", async () => {
    viewport(false);
    await renderLogin({ ...northwind, logo_url: LOGO, logo_type: "image/svg+xml", login_image_url: HERO, login_image_type: "image/png" });
    expect(art()).toBeNull();
    expect(document.querySelector(`img[src="${HERO}"]`)).toBeNull();
    // The heading still carries the brand.
    expect(screen.getByRole("heading", { level: 1, name: "Northwind" })).toBeInTheDocument();
    expect(screen.getByTestId("brand-mark")).toHaveAttribute("src", LOGO);
  });

  it("widening the window brings the image in and narrowing takes it out", async () => {
    const setTwoColumns = viewport(false);
    await renderLogin({ ...northwind, login_image_url: HERO, login_image_type: "image/png" });
    expect(art()).toBeNull();
    setTwoColumns(true);
    expect(art()).toHaveAttribute("src", HERO);
    setTwoColumns(false);
    expect(art()).toBeNull();
  });

  it("where matchMedia does not exist the page still renders, without the image", async () => {
    vi.stubGlobal("matchMedia", undefined);
    await renderLogin({ ...northwind, login_image_url: HERO, login_image_type: "image/png" });
    expect(art()).toBeNull();
    expect(screen.getByLabelText("Password")).toBeInTheDocument();
  });
});

describe("UI-26 the split sign-in page: structure and emphasis", () => {
  it("one main region with the controls, one level-1 heading, and a right panel hidden from assistive technology", async () => {
    viewport(true);
    await renderLogin({ ...northwind, login_image_url: HERO, login_image_type: "image/png" });
    const main = screen.getByRole("main");
    expect(screen.getAllByRole("main")).toHaveLength(1);
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
    expect(within(main).getByRole("heading", { level: 1, name: "Northwind" })).toBeInTheDocument();
    expect(within(main).getByText("Sign in to see your setups and tokens.")).toBeInTheDocument();
    expect(within(main).getByLabelText("Username")).toBeInTheDocument();
    // The picture is outside the main region, in a container hidden from assistive technology.
    expect(main.contains(art())).toBe(false);
    expect(art()!.closest('[aria-hidden="true"]')).not.toBeNull();
    // DOM order is reading order: the controls come before the picture.
    expect(main.compareDocumentPosition(art()!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("tab order is SSO, Username, Password, Sign in as admin, and nothing in the picture takes focus", async () => {
    viewport(true);
    await renderLogin({ ...northwind, login_image_url: HERO, login_image_type: "image/png" });
    const focusable = [...document.querySelectorAll<HTMLElement>("a[href], button, input, [tabindex]")].filter((el) => !el.hasAttribute("disabled"));
    expect(focusable.map((el) => el.textContent || el.getAttribute("name"))).toEqual([
      "Sign in with SSO",
      "username",
      "password",
      "Sign in as admin",
    ]);
  });

  it("Sign in as admin is the primary button when it is the only way in, and secondary beside SSO", async () => {
    viewport(true);
    await renderLogin(plain);
    expect(screen.getByRole("button", { name: "Sign in as admin" }).className).not.toMatch(/primary/);
    expect(screen.getByRole("link", { name: "Sign in with SSO" }).className).toMatch(/primary/);
  });

  it("local only: Sign in as admin is primary", async () => {
    viewport(true);
    await renderLogin(plain, { "GET /api/v1/auth/methods": { oidc: false, local: true } });
    expect((await screen.findByRole("button", { name: "Sign in as admin" })).className).toMatch(/primary/);
  });

  it("when the options fail to load, the local form shows with a primary button", async () => {
    viewport(true);
    await renderLogin(plain, { "GET /api/v1/auth/methods": () => errorResponse(500, "internal", "boom") });
    expect((await screen.findByRole("button", { name: "Sign in as admin" })).className).toMatch(/primary/);
    expect(screen.getByRole("alert")).toHaveTextContent("Could not load the sign-in options");
  });
});

// SPDX-License-Identifier: MIT
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { App } from "../App";
import { BrandMark } from "../components";
import { barRoutes, developerSession, errorResponse, mockApi, noRoleSession } from "../test/mockApi";

const northwind = { name: "Northwind", logo_url: "/api/v1/branding/logo" };
const anonymous = {
  "GET /api/v1/session": () => errorResponse(401, "unauthenticated", "sign in required"),
  "GET /api/v1/auth/methods": { oidc: true, local: true },
};

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  );
}

beforeEach(() => {
  document.title = "Loading…";
});

describe("BRAND-6 the UI shows the deployment's name and logo", () => {
  it("BRAND-1 with no custom branding it is Hourglass and the built-in mark", async () => {
    mockApi({ ...anonymous, "GET /api/v1/branding": { name: "Hourglass", logo_url: null } });
    renderAt("/login");
    expect(await screen.findByRole("heading", { name: "Hourglass" })).toBeInTheDocument();
    expect(screen.getByTestId("brand-mark").tagName.toLowerCase()).toBe("svg");
    expect(document.title).toBe("Hourglass");
  });

  it("the sign-in page shows the custom name, the custom logo and the page title", async () => {
    mockApi({ ...anonymous, "GET /api/v1/branding": northwind });
    renderAt("/login");
    expect(await screen.findByRole("heading", { name: "Northwind" })).toBeInTheDocument();
    expect(screen.queryByText(/Hourglass/)).not.toBeInTheDocument();
    const logo = screen.getByTestId("brand-mark");
    expect(logo.tagName.toLowerCase()).toBe("img");
    expect(logo).toHaveAttribute("src", "/api/v1/branding/logo");
    // Decorative, like the built-in mark: the name is right beside it.
    expect(logo).toHaveAttribute("alt", "");
    expect(logo).toHaveAttribute("aria-hidden", "true");
    expect(document.title).toBe("Northwind");
  });

  it("a custom name without a custom logo keeps the built-in mark", async () => {
    mockApi({ ...anonymous, "GET /api/v1/branding": { name: "Northwind", logo_url: null } });
    renderAt("/login");
    expect(await screen.findByRole("heading", { name: "Northwind" })).toBeInTheDocument();
    expect(screen.getByTestId("brand-mark").tagName.toLowerCase()).toBe("svg");
  });

  it("AUTH-5 the not-authorized sentence names the deployment", async () => {
    mockApi({ "GET /api/v1/session": noRoleSession, "GET /api/v1/branding": northwind });
    renderAt("/setups");
    expect(
      await screen.findByText("You are not authorized to use Northwind. Reach out to your admin."),
    ).toBeInTheDocument();
    expect(screen.queryByText(/Hourglass/)).not.toBeInTheDocument();
  });

  it("the top bar shows the custom name and logo", async () => {
    mockApi({ "GET /api/v1/session": developerSession, ...barRoutes, "GET /api/v1/branding": northwind });
    renderAt("/usage");
    const banner = await screen.findByRole("banner");
    expect(banner).toHaveTextContent("Northwind");
    expect(banner).not.toHaveTextContent("Hourglass");
    expect(banner.querySelector("img")).toHaveAttribute("src", "/api/v1/branding/logo");
  });

  it("draws nothing that names the product until the branding is known", async () => {
    let answer!: (r: Response) => void;
    const pending = new Promise<Response>((resolve) => (answer = resolve));
    const { fetchMock } = mockApi(anonymous);
    const others = fetchMock.getMockImplementation()!;
    fetchMock.mockImplementation((input, init) =>
      String(input) === "/api/v1/branding" ? pending : others(input, init),
    );
    renderAt("/login");
    // The session is asked for at the same time, not after the branding.
    await waitFor(() => expect(fetchMock.mock.calls.map((c) => String(c[0]))).toContain("/api/v1/session"));
    expect(screen.getByText("Loading…")).toBeInTheDocument();
    expect(screen.queryByRole("heading")).not.toBeInTheDocument();
    expect(document.title).toBe("Loading…");

    answer(new Response(JSON.stringify(northwind), { status: 200, headers: { "Content-Type": "application/json" } }));
    expect(await screen.findByRole("heading", { name: "Northwind" })).toBeInTheDocument();
    expect(document.title).toBe("Northwind");
  });

  it("falls back to the built-in branding when the branding cannot be read", async () => {
    mockApi({ ...anonymous, "GET /api/v1/branding": () => errorResponse(500, "internal", "boom") });
    renderAt("/login");
    expect(await screen.findByRole("heading", { name: "Hourglass" })).toBeInTheDocument();
    expect(document.title).toBe("Hourglass");
  });

  it("a BrandMark rendered alone is the built-in mark", () => {
    render(<BrandMark />);
    expect(screen.getByTestId("brand-mark").tagName.toLowerCase()).toBe("svg");
  });
});

// SPDX-License-Identifier: MIT
// Release, Transfer and the badge of a hold with an open request: the same on Setups and on My usage.
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useBrowserZone } from "../../test/browserZone";
import { errorResponse, mockApi } from "../../test/mockApi";
import UsagePage from "../usage";
import SetupsPage from "./index";
import type { OpenRequest } from "./openRequest";
import { at, button, can, count, dialog, EIGHT, held, hold, holdBack, HOLDS, keys, list, mine, mountPage, NOW, RELEASE, request, routes, SETUPS } from "./requestFixtures";

useBrowserZone("America/Los_Angeles");
beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(NOW);
});

interface State {
  open?: OpenRequest & { overdue?: boolean };
  /** The feature is available to the viewer. */
  feature?: boolean;
  deployed?: boolean;
  releasing?: boolean;
  /** The viewer no longer has the hold. */
  gone?: boolean;
  offered?: boolean;
}
interface Page {
  name: string;
  heading: string;
  /** The page's own list. */
  read: string;
  page: JSX.Element;
  answer: (s: State) => unknown;
}
const offer = { transfer_to: "Bob Example", offer_version: 1 };
const PAGES: Page[] = [
  {
    name: "Setups", heading: "Setups", read: SETUPS, page: <SetupsPage />,
    answer: (s) => {
      if (s.gone) return list(held(undefined, { holder: { ...mine, user_id: 9, hold_id: 95, name: "Bob Example", is_you: false } }));
      const automation = s.open ? can(false, false, request(s.open)) : s.feature ? can(true) : undefined;
      return list(held(automation, { deployed: !!s.deployed, holder: { ...mine, release_requested_at: s.releasing ? at(-1) : null, ...(s.offered ? offer : {}) } }));
    },
  },
  {
    name: "My usage", heading: "My usage", read: HOLDS, page: <UsagePage />,
    answer: (s) => {
      if (s.gone) return { holds: [] };
      const { overdue: _, ...open } = s.open ?? ({} as Partial<NonNullable<State["open"]>>);
      return {
        holds: [
          hold({
            deployed: !!s.deployed, release_requested_at: s.releasing ? at(-1) : null, ...(s.offered ? offer : {}),
            ...(s.feature ? { automation_available: true as const } : {}), ...(s.open ? { open_request: open as OpenRequest } : {}),
          }),
        ],
      };
    },
  },
];
const deploy = (phase: OpenRequest["phase"], overdue = false) => ({ action: "deploy" as const, phase, run_at: phase === "scheduled" ? EIGHT : null, overdue });
const undeploy = (phase: OpenRequest["phase"], overdue = false) => ({ ...deploy(phase, overdue), action: "undeploy" as const });

/** The page with one hold in `shown`; every read after the first gives `next`. */
const start = async (p: Page, shown: State, next: unknown = p.answer(shown), over: Record<string, unknown> = {}) => {
  let reads = 0;
  const mock = mockApi(
    routes({ [p.read]: () => (reads++ === 0 ? p.answer(shown) : typeof next === "function" ? next() : next), [RELEASE]: { ...hold({ active: false }) }, ...over }),
  );
  mountPage(p.page);
  await screen.findByRole("button", { name: "Release" });
  await waitFor(() => expect(count(mock.calls, "GET /api/v1/me")).toBe(1));
  mock.calls.length = 0;
  return mock;
};
const QUESTION = "Automation is deploying lab-03 now, and may still finish after you release it.";
const QUESTION_DUE = "Automation has been asked to deploy lab-03, and may still do so after you release it.";

describe.each(PAGES)("DEP-19 Release on $name", (p) => {
  it.each([
    ["deploy scheduled", deploy("scheduled"), undefined, "Released lab-03. Its request was cancelled."],
    ["deploy starting", deploy("due"), QUESTION_DUE, "Released lab-03. Its request was closed. Automation may still finish it."],
    ["deploy overdue", deploy("due", true), QUESTION_DUE, "Released lab-03. Its request was closed. Automation may still finish it."],
    ["deploy in progress", deploy("in_progress"), QUESTION, "Released lab-03. Its request was closed. Automation may still finish it."],
    ["undeploy scheduled", undeploy("scheduled"), undefined, "Released lab-03. Its request was cancelled."],
    ["undeploy starting", undeploy("due"), undefined, "Released lab-03. Its request was closed. Automation may still finish it."],
    ["undeploy overdue", undeploy("due", true), undefined, "Released lab-03. Its request was closed. Automation may still finish it."],
    ["undeploy in progress", undeploy("in_progress"), undefined, "Released lab-03. Its request was closed. Automation may still finish it."],
  ])("DEP-19 release asks first only while a deploy is starting or in progress: %s", async (_name, open, question, toast) => {
    const { calls } = await start(p, { open, feature: true });
    await userEvent.click(button("Release"));
    if (question) {
      expect(await screen.findByRole("dialog", { name: "Release lab-03?" })).toHaveTextContent(question);
      expect(within(dialog()).getAllByRole("button").map((b) => b.textContent)).toEqual(["×", "Release", "Keep it"]);
      expect(button("Keep it")).toHaveFocus();
      expect(keys(calls)).toEqual([p.read]); // nothing sent yet
      await userEvent.click(within(dialog()).getByRole("button", { name: "Release" }));
    }
    expect(await screen.findByText(toast)).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull();
    // One read before the release, and none between the holder's yes and the release.
    expect(keys(calls).slice(0, 2)).toEqual([p.read, RELEASE]);
    expect(count(calls, RELEASE)).toBe(1);
    if (question) expect(screen.getByRole("heading", { level: 1, name: p.heading })).toHaveFocus();
  });

  it.each(["Keep it", "Close", "Escape"])("DEP-19 %s releases nothing and gives the focus back to Release", async (how) => {
    const { calls, fetchMock } = await start(p, { open: deploy("in_progress"), feature: true });
    const go = holdBack(fetchMock, p.read);
    await userEvent.click(button("Release"));
    expect(button("Release")).toBeDisabled();
    // A browser takes the focus from a disabled button; jsdom does not, and cannot blur one either.
    const heading = screen.getByRole("heading", { level: 1, name: p.heading });
    act(() => {
      heading.focus();
      heading.blur();
    });
    expect(document.body).toHaveFocus();
    await go();
    await screen.findByRole("dialog");
    if (how === "Escape") await userEvent.keyboard("{Escape}");
    else await userEvent.click(button(how));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(button("Release")).toBeEnabled();
    expect(button("Release")).toHaveFocus();
    expect(keys(calls)).toEqual([p.read]);
  });

  it("DEP-19 a refused release is said in the question, which stays; a refresh does not change it", async () => {
    let now: State = { open: deploy("in_progress"), feature: true };
    await start(p, now, () => p.answer(now), { [RELEASE]: errorResponse(409, "hook_veto", "The rack is being moved.") });
    await userEvent.click(button("Release"));
    await userEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Release" }));
    expect(await within(dialog()).findByRole("alert")).toHaveTextContent("The rack is being moved.");
    now = { feature: true };
    act(() => void window.dispatchEvent(new Event("focus")));
    await screen.findByText("Acquired"); // the page behind has the new list
    expect(dialog()).toHaveTextContent(QUESTION);
  });

  describe("DEP-19 release goes by the hold as read again", () => {
    it("scheduled on the page, in progress by now: it asks", async () => {
      const { calls } = await start(p, { open: deploy("scheduled"), feature: true }, p.answer({ open: deploy("in_progress"), feature: true }));
      await userEvent.click(button("Release"));
      expect(await screen.findByRole("dialog", { name: "Release lab-03?" })).toHaveTextContent(QUESTION);
      expect(count(calls, RELEASE)).toBe(0);
    });

    it("an undeploy on the page, a deploy by now: it asks", async () => {
      await start(p, { open: undeploy("scheduled"), feature: true }, p.answer({ open: deploy("due"), feature: true }));
      await userEvent.click(button("Release"));
      expect(await screen.findByRole("dialog", { name: "Release lab-03?" })).toHaveTextContent(QUESTION_DUE);
    });

    it("in progress on the page, ended by now: it releases at once, with today's toast", async () => {
      await start(p, { open: deploy("in_progress"), feature: true }, p.answer({ feature: true }));
      await userEvent.click(button("Release"));
      expect(await screen.findByText("Released lab-03.")).toBeInTheDocument();
      expect(screen.queryByRole("dialog")).toBeNull();
    });

    it("already pending release: nothing is sent, and the row says Releasing", async () => {
      const { calls } = await start(p, { open: deploy("in_progress"), feature: true }, p.answer({ open: deploy("in_progress"), feature: true, releasing: true }));
      await userEvent.click(button("Release"));
      expect(await screen.findByText("Releasing")).toBeInTheDocument();
      expect(screen.queryByRole("dialog")).toBeNull();
      expect(screen.queryByRole("alert")).toBeNull();
      expect(count(calls, RELEASE)).toBe(0);
    });

    it("the hold is gone: nothing is released, and the page says so", async () => {
      const { calls } = await start(p, { open: deploy("scheduled"), feature: true }, p.answer({ gone: true }));
      await userEvent.click(button("Release"));
      expect((await screen.findByRole("alert")).textContent).toBe("You no longer hold lab-03. Nothing was released.");
      expect(count(calls, RELEASE)).toBe(0);
    });

    it.each([
      ["an error", () => errorResponse(500, "internal", "Something went wrong.")],
      ["no answer", () => { throw new TypeError("network"); }],
    ])("%s: nothing is released, and the page says only that", async (_name, next) => {
      const { calls } = await start(p, { open: deploy("scheduled"), feature: true }, next);
      await userEvent.click(button("Release"));
      expect((await screen.findByRole("alert")).textContent).toBe("Could not check lab-03, so nothing was released. Try again.");
      expect(screen.getAllByRole("alert")).toHaveLength(1);
      expect(count(calls, RELEASE)).toBe(0);
      expect(button("Release")).toBeEnabled();
    });

    it("the buttons of the row are disabled while the list is read", async () => {
      const { calls, fetchMock } = await start(p, { open: deploy("scheduled"), feature: true });
      const go = holdBack(fetchMock, p.read);
      await userEvent.click(button("Release"));
      expect(button("Release")).toBeDisabled();
      expect(button("Transfer")).toBeDisabled();
      expect(count(calls, RELEASE)).toBe(0);
      await go();
      expect(await screen.findByText("Released lab-03. Its request was cancelled.")).toBeInTheDocument();
    });

    it("a user without the feature whose earlier request is still open: the read and the question happen for them too", async () => {
      const { calls } = await start(p, { open: deploy("in_progress") });
      await userEvent.click(button("Release"));
      expect(await screen.findByRole("dialog", { name: "Release lab-03?" })).toBeInTheDocument();
      expect(keys(calls)).toEqual([p.read]);
    });
  });

  it.each([
    ["the feature is off", {}],
    ["the feature is off, deployed", { deployed: true }],
    ["the feature is available, no open request", { feature: true }],
    ["the feature is available, no open request, deployed", { feature: true, deployed: true }],
  ])("DEP-19 release with no request shown reads nothing first: %s", async (_name, state) => {
    const { calls } = await start(p, state);
    await userEvent.click(button("Release"));
    expect(await screen.findByText("Released lab-03.")).toBeInTheDocument();
    expect(keys(calls)[0]).toBe(RELEASE);
    expect(screen.queryByRole("dialog")).toBeNull();
    // Then what the page always read after a release, and nothing else.
    const after = p.name === "Setups" ? [SETUPS, "GET /api/v1/me"] : [HOLDS, "GET /api/v1/me", "GET /api/v1/me/ledger"];
    await waitFor(() => expect(calls).toHaveLength(1 + after.length));
    expect(keys(calls).slice(1).sort()).toEqual([...after].sort());
  });

  it.each([
    ["no request", {}, "Release requested for lab-03. It completes when the setup is torn down."],
    ["undeploy scheduled", { open: undeploy("scheduled") }, "Release requested for lab-03. It completes when the setup is torn down. Its request was cancelled."],
    ["undeploy starting", { open: undeploy("due") }, "Release requested for lab-03. It completes when the setup is torn down. Its request was cancelled."],
    ["undeploy in progress", { open: undeploy("in_progress") }, "Release requested for lab-03. It completes when the setup is torn down."],
  ])("DEP-20 the toast of a release that waits for the teardown: %s", async (_name, state, toast) => {
    await start(p, { deployed: true, ...state }, undefined, { [RELEASE]: hold({ release_requested_at: at(0) }) });
    await userEvent.click(button("Release"));
    expect(await screen.findByText(toast)).toBeInTheDocument();
  });
});

describe.each(PAGES)("DEP-20 Transfer on $name", (p) => {
  const cases = [
    ["deploy scheduled", deploy("scheduled"), "lab-03 is scheduled to deploy Dec 30, 08:00 PST. If the transfer is accepted first, that request is cancelled. If not, it still runs at its time."],
    ["undeploy scheduled", undeploy("scheduled"), "lab-03 is scheduled to undeploy Dec 30, 08:00 PST. If the transfer is accepted first, that request is cancelled. If not, it still runs at its time."],
    ["deploy starting", deploy("due"), "A deployment of lab-03 is starting. The request is cancelled when the transfer is accepted."],
    ["undeploy starting", undeploy("due"), "An undeploy of lab-03 is starting. The request is cancelled when the transfer is accepted."],
    ["deploy in progress", deploy("in_progress"), "Automation is deploying lab-03 now. The request is closed when the transfer is accepted, but automation may still finish it."],
    ["undeploy in progress", undeploy("in_progress"), "Automation is undeploying lab-03 now. The request is closed when the transfer is accepted, but automation may still finish it."],
  ] as const;
  it.each(cases.flatMap((c) => [false, true].map((offered) => [...c, offered] as const)))(
    "DEP-20 transfer dialog says the request is cancelled: %s, %s, %s, offered already %s",
    async (_name, open, text, offered) => {
      await start(p, { open, offered });
      await userEvent.click(button(offered ? "Transfer pending" : "Transfer"));
      expect(within(dialog()).getByText(text)).toHaveAttribute("role", "status");
    },
  );

  it.each([{}, { feature: true }])("DEP-20 with no open request the dialog is as before: %o", async (state) => {
    const { calls } = await start(p, state);
    await userEvent.click(button("Transfer"));
    expect(dialog()).not.toHaveTextContent(/request|utomation/);
    expect(within(dialog()).queryByRole("status")).toBeNull();
    expect(within(dialog()).getAllByRole("button").map((b) => b.textContent)).toEqual(["×", "Offer transfer", "Close"]);
    expect(calls).toEqual([]);
  });
});

it("DEP-20 the recipient's dialog says nothing about a request", async () => {
  const offered = held(can(false, false, request({ phase: "in_progress" })), {
    holder: { ...mine, user_id: 9, hold_id: 95, name: "Bob Example", is_you: false, transfer_offered: true, offer_version: 1 },
  });
  mockApi(routes({ [SETUPS]: list(offered) }));
  mountPage(<SetupsPage />);
  await userEvent.click(await screen.findByRole("button", { name: "Review transfer for lab-03" }));
  expect(dialog()).not.toHaveTextContent(/request|utomation/);
});

describe.each(PAGES)("DEP-7 the badge on $name", (p) => {
  it.each([
    ["the feature is off", {}, "Acquired · deploying"],
    ["the feature is available", { feature: true }, "Acquired"],
    ["deploy scheduled", { feature: true, open: deploy("scheduled") }, "Acquired"],
    ["deploy scheduled, the feature is off since", { open: deploy("scheduled") }, "Acquired"],
    ["deploy starting", { feature: true, open: deploy("due") }, "Acquired · deploying"],
    ["deploy overdue", { feature: true, open: deploy("due", true) }, "Acquired · deploying"],
    ["deploy in progress", { open: deploy("in_progress") }, "Acquired · deploying"],
    ["undeploy in progress", { feature: true, open: undeploy("in_progress") }, "Acquired"],
    ["deployed", { feature: true, deployed: true, open: undeploy("in_progress") }, "Deployed"],
    ["deployed, the feature is off", { deployed: true }, "Deployed"],
  ])("DEP-7 one badge rule on Setups and My usage: %s", async (_name, state, badge) => {
    await start(p, state);
    const cell = button("Release").closest("tr")!.querySelectorAll("td")[1]!;
    expect(cell.firstElementChild!.textContent).toBe(badge);
    if (p.name === "My usage") expect(cell.textContent).toBe(badge); // no status text there
  });
});

it("DEP-19 on Setups a selector that hides the setup is not taken for the end of the hold", async () => {
  let shown: unknown = PAGES[0]!.answer({ open: deploy("scheduled"), feature: true });
  const { calls } = mockApi(routes({ [SETUPS]: () => shown }));
  mountPage(<SetupsPage />);
  await screen.findByRole("button", { name: "Release" });
  await userEvent.type(screen.getByRole("textbox", { name: "Label selector" }), "tier=gold");
  await userEvent.click(button("Filter"));
  await waitFor(() => expect(calls.some((c) => c.url.includes("selector="))).toBe(true));
  shown = list();
  await userEvent.click(button("Release"));
  expect((await screen.findByRole("alert")).textContent).toBe("Could not check lab-03, so nothing was released. Try again.");
  expect(count(calls, RELEASE)).toBe(0);
});

// SPDX-License-Identifier: MIT
// The scripted "customer service" of the integration scenario (e2e/browser/tests/integration.spec.ts).
//
// It plays both halves of docs/integrating.md without any Hourglass code:
//   - a webhook receiver that verifies X-Hourglass-Signature (HMAC-SHA256 of the raw body, hex, "sha256=" prefix)
//     and records every event it accepts;
//   - a reporter that sends the full set of reported weights (when it has any), the full set of deployed setups and
//     the lab pressure with its service token, once on command and then every few seconds like a real service would
//     (a heartbeat), until it is told to go silent. Weights go first, then deployments (docs/integrating.md);
//   - the automation that carries out deployment requests (docs/design/deployment-requests.md): the receiver decides on
//     each submit (accepts, or refuses with a message per field), can be taken down and brought back, and can miss
//     deployment_request.due; `Automation` reads the open requests and reports how each is going. The scenario says when.
// Reports carry no observed_at, so Hourglass stamps them with its own (movable) clock.
import crypto from "node:crypto";
import http from "node:http";

export interface ReceivedEvent {
  type: string;
  at: number; // receipt order, 1-based
  headerType: string;
  body: {
    type: string;
    time: string;
    user: { username: string; email: string } | null;
    setup: { name: string } | null;
    hold: { id: number; setup: string; release_requested_at: string | null; released_at: string | null } | null;
    data: Record<string, unknown>;
  };
}

/** The answer to one field, as the service gets it: exactly one member. */
export type Answer = { choice: string } | { text: string } | { preset: string } | { secret: string } | { checked: boolean };

/** The body of deployment_request.submit. It holds what people typed as secrets: never print one. */
export interface SubmitCall {
  type: string;
  time: string;
  test: boolean;
  request: { id: number; replaces: number | null; action: "deploy" | "undeploy"; run_at: string | null; release_when_deleted: boolean; answers: Record<string, Answer> };
  user: { username: string; email: string } | null;
  setup: { name: string } | null;
  hold: { id: number; setup: string } | null;
}
export type Decision = { accepted: true } | { accepted: false; message: string; fields?: Record<string, string> };

const SUBMIT = "deployment_request.submit";
const DUE = "deployment_request.due";

export class Receiver {
  readonly events: ReceivedEvent[] = [];
  /** Every submit that was asked, oldest first. Not among `events`, because a submit holds secrets. */
  readonly submits: SubmitCall[] = [];
  /** What the service says to a submit. */
  decide: (call: SubmitCall) => Decision = () => ({ accepted: true });
  /** While true the service misses deployment_request.due: it answers 503 and keeps only the ids of the requests, in `missed`. */
  missDue = false;
  readonly missed: number[] = [];
  /** Requests refused because the signature did not verify (must stay 0). */
  badSignatures = 0;
  private seq = 0;
  private server?: http.Server;

  constructor(private readonly secret: string, private readonly port: number) {}

  start(): Promise<void> {
    this.server = http.createServer((req, res) => {
      const chunks: Buffer[] = [];
      req.on("data", (c: Buffer) => chunks.push(c));
      req.on("end", () => {
        const raw = Buffer.concat(chunks);
        const want = "sha256=" + crypto.createHmac("sha256", this.secret).update(raw).digest("hex");
        const got = String(req.headers["x-hourglass-signature"] ?? "");
        const ok = got.length === want.length && crypto.timingSafeEqual(Buffer.from(got), Buffer.from(want));
        if (req.method !== "POST" || !ok) {
          this.badSignatures++;
          res.writeHead(401).end();
          return;
        }
        const type = String(req.headers["x-hourglass-event"] ?? "");
        const body = JSON.parse(raw.toString("utf8"));
        if (type === SUBMIT) {
          this.submits.push(body as SubmitCall);
          res.writeHead(200, { "content-type": "application/json" }).end(JSON.stringify(this.decide(body as SubmitCall)));
          return;
        }
        if (type === DUE && this.missDue) {
          this.missed.push(body.data.request.id);
          res.writeHead(503).end();
          return;
        }
        this.events.push({
          type,
          headerType: type,
          at: ++this.seq,
          body,
        });
        res.writeHead(200).end();
      });
    });
    return new Promise((resolve, reject) => {
      this.server!.once("error", reject);
      this.server!.listen(this.port, "0.0.0.0", () => resolve());
    });
  }

  /** Takes the receiver down: nothing listens on its port until `start`. Kept connections are closed too. */
  stop(): Promise<void> {
    return new Promise((resolve) => {
      if (!this.server) return resolve();
      this.server.close(() => resolve());
      this.server.closeAllConnections();
    });
  }

  /** Events of a type that arrived after `after` (a value of `mark()`), optionally filtered. */
  of(type: string, pred: (e: ReceivedEvent) => boolean = () => true, after = 0): ReceivedEvent[] {
    return this.events.filter((e) => e.type === type && e.at > after && pred(e));
  }

  /** A position in the event stream; later calls to `of` can ask for what came after it. */
  mark(): number {
    return this.seq;
  }

  /** Waits for at least one matching event; returns all matches so far. */
  async waitFor(type: string, pred: (e: ReceivedEvent) => boolean = () => true, after = 0, timeoutMs = 90_000): Promise<ReceivedEvent[]> {
    const end = Date.now() + timeoutMs;
    for (;;) {
      const m = this.of(type, pred, after);
      if (m.length > 0) return m;
      if (Date.now() > end) throw new Error(`no ${type} webhook within ${timeoutMs / 1000} s; received: ${this.events.map((e) => e.type).join(", ") || "nothing"}`);
      await new Promise((r) => setTimeout(r, 500));
    }
  }
}

export interface ReportedWeight {
  setup: string;
  weight: number;
  attributes?: Record<string, string>;
}

export class Reporter {
  private weights: ReportedWeight[] | null = null; // null: this service does not report weights (yet)
  private weightsSilent = false;
  private deployed: string[] = [];
  private pressure = 0.02;
  private silent = false;
  private timer?: NodeJS.Timeout;
  private chain: Promise<unknown> = Promise.resolve();
  /** The last response status of each report route, for assertions. */
  readonly last: { pressure?: number; deployments?: number; weights?: number } = {};

  constructor(private readonly base: string, private token: string, private readonly heartbeatMs = 20_000) {}

  /** Starts the heartbeat. Nothing is sent until `send` or the first tick. */
  start() {
    this.timer = setInterval(() => void this.send(), this.heartbeatMs);
  }
  stop() {
    if (this.timer) clearInterval(this.timer);
  }

  /** The service goes quiet: no reports at all until `resume`. */
  goSilent() {
    this.silent = true;
  }
  async resume() {
    this.silent = false;
    await this.send();
  }

  /** From now on every send carries this complete set of weights, before the deployments. */
  async setWeights(weights: ReportedWeight[]) {
    this.weights = weights;
    this.weightsSilent = false;
    await this.send();
  }
  /** The service stops sending weights but keeps sending deployments and pressure. */
  async stopWeights() {
    this.weightsSilent = true;
    await this.chain; // a send already under way has finished when this returns
  }

  async report(deployed: string[], pressure = this.pressure) {
    this.deployed = deployed;
    this.pressure = pressure;
    await this.send();
  }

  /** Sends both reports now (serialized, so a command and a heartbeat never overtake each other). */
  send(): Promise<void> {
    if (this.silent) return Promise.resolve();
    const run = this.chain.then(async () => {
      if (this.silent) return;
      const h = { authorization: `Bearer ${this.token}`, "content-type": "application/json" };
      if (this.weights !== null && !this.weightsSilent) {
        const w = await fetch(`${this.base}/api/v1/integration/weights`, { method: "PUT", headers: h, body: JSON.stringify({ weights: this.weights }) });
        this.last.weights = w.status;
      }
      const p = await fetch(`${this.base}/api/v1/integration/pressure`, { method: "PUT", headers: h, body: JSON.stringify({ value: this.pressure }) });
      this.last.pressure = p.status;
      const d = await fetch(`${this.base}/api/v1/integration/deployments`, {
        method: "PUT",
        headers: h,
        body: JSON.stringify({ deployments: this.deployed.map((setup) => ({ setup, labels: { reporter: "e2e" } })) }),
      });
      this.last.deployments = d.status;
    });
    this.chain = run.catch(() => undefined);
    return run;
  }

  setToken(t: string) {
    this.token = t;
  }
}

/** An open request as the service reads it: a secret answer says only that one was given. */
export interface OpenRequest {
  id: number;
  action: "deploy" | "undeploy";
  phase: "scheduled" | "due" | "in_progress";
  run_at: string | null;
  due_at: string | null;
  release_when_deleted: boolean;
  setup: { name: string };
  hold: { id: number };
  answers: Record<string, unknown>;
}

/** The half of the service that carries out deployment requests: what it reads, and what it reports. */
export class Automation {
  /** Every answer Hourglass gave it, for the search for secrets. */
  readonly answers: string[] = [];

  constructor(private readonly base: string, private readonly token: string) {}

  private async call(method: string, path: string, body?: unknown): Promise<{ status: number; text: string }> {
    const r = await fetch(`${this.base}/api/v1/integration/deployment-requests${path}`, {
      method,
      headers: { authorization: `Bearer ${this.token}`, "content-type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const text = await r.text();
    this.answers.push(text);
    return { status: r.status, text };
  }

  /** The open requests: the authority on what there is to do, whatever events arrived. */
  async open(): Promise<{ mode: string; requests: OpenRequest[] }> {
    const { status, text } = await this.call("GET", "");
    if (status !== 200) throw new Error(`reading the open requests answered ${status}: ${text}`);
    return JSON.parse(text);
  }

  async report(id: number, phase: "in_progress" | "succeeded" | "failed", message: string, resolved?: Record<string, string>): Promise<void> {
    const { status, text } = await this.call("POST", `/${id}/status`, { phase, message, resolved });
    if (status !== 200) throw new Error(`reporting ${phase} on request ${id} answered ${status}: ${text}`);
  }
}

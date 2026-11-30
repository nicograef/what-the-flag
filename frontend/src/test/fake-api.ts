import { StatusReply } from "@/test/status-reply";

export { StatusReply };

/** A recorded request; `route` reads like `"GET /api/health"`. */
interface FakeCall {
  route: string;
  body: unknown;
  init: RequestInit;
}

export type Json =
  string | number | boolean | null | Json[] | { [key: string]: Json };

/** A one-shot trouble: a lost request or response, an error envelope, or a slow reply. */
type Upset =
  | { kind: "lost"; delivered: boolean }
  | { kind: "error"; status: number; code: string }
  | { kind: "slow"; ms: number };

/** The path of a fetch input, whichever form it takes. */
function pathOf(input: RequestInfo | URL): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.href;
  return input.url;
}

function callOf(input: RequestInfo | URL, init?: RequestInit): FakeCall {
  const method = init?.method ?? "GET";
  return {
    route: `${method} ${pathOf(input)}`,
    body: typeof init?.body === "string" ? JSON.parse(init.body) : undefined,
    init: init ?? {},
  };
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

type Reply = {
  status: number;
  body: Json | ((call: FakeCall) => Json | StatusReply);
};

/** The fake server behind `createApiClient`; an unknown route rejects with its name. */
export class FakeApi {
  readonly calls: FakeCall[] = [];
  private readonly replies = new Map<string, Reply>();
  /** One-shot replies that take the place of a route's next fetches, in order. */
  private readonly upsets = new Map<string, Upset[]>();

  respond(
    route: string,
    body: Json | ((call: FakeCall) => Json | StatusReply),
    status = 200,
  ): this {
    this.replies.set(route, { status, body });
    return this;
  }

  fail(route: string, status: number, code: string, field?: string): this {
    const error: Json = { code, message: `fake ${code}` };
    if (field !== undefined) error.field = field;
    return this.respond(route, { error }, status);
  }

  /**
   * The route's next fetch fails as the network does. `delivered` lets the server handle the
   * request first, so only its response is lost.
   */
  reject(route: string, { delivered = false } = {}): this {
    return this.upset(route, { kind: "lost", delivered });
  }

  /** The route's next fetch answers with an error envelope; later ones reply as before. */
  failOnce(route: string, status: number, code: string): this {
    return this.upset(route, { kind: "error", status, code });
  }

  /** The route's next fetch replies as usual, `ms` later. */
  delayOnce(route: string, ms: number): this {
    return this.upset(route, { kind: "slow", ms });
  }

  private upset(route: string, upset: Upset): this {
    this.upsets.set(route, [...(this.upsets.get(route) ?? []), upset]);
    return this;
  }

  /** The route's reply to call, after its body function, if any, handled the request. */
  private answer(call: FakeCall): Response {
    const reply = this.replies.get(call.route);
    if (!reply) throw new Error(`FakeApi: no reply for ${call.route}`);

    const out =
      typeof reply.body === "function" ? reply.body(call) : reply.body;
    const { status, body } =
      out instanceof StatusReply ? out : { status: reply.status, body: out };
    return jsonResponse(status, body);
  }

  readonly fetch: typeof fetch = async (input, init) => {
    const call = callOf(input, init);
    this.calls.push(call);

    const upset = this.upsets.get(call.route)?.shift();
    if (upset?.kind === "slow") {
      await new Promise((resolve) => {
        setTimeout(resolve, upset.ms);
      });
    }
    if (upset?.kind === "error") {
      return jsonResponse(upset.status, {
        error: { code: upset.code, message: `fake ${upset.code}` },
      });
    }
    if (upset?.kind === "lost" && !upset.delivered) {
      throw new TypeError("Failed to fetch");
    }
    const response = this.answer(call);
    if (upset?.kind === "lost") throw new TypeError("Failed to fetch");
    return response;
  };
}

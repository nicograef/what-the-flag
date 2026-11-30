import type { Json } from "@/test/fake-api";

/** A reply a body function returns when it answers with a status of its own. */
export class StatusReply {
  readonly status: number;
  readonly body: Json;

  constructor(status: number, body: Json) {
    this.status = status;
    this.body = body;
  }
}

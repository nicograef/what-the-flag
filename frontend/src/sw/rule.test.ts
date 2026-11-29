import { expect, it } from "vitest";
import { requestRule } from "@/sw/rule";

const origin = "https://what-the-flag.de";

it.each([
  {
    name: "bypasses GET /api/me",
    method: "GET",
    url: "/api/me",
    mode: "cors",
    rule: "bypass",
  },
  {
    name: "bypasses a navigation to /api/health",
    method: "GET",
    url: "/api/health",
    mode: "navigate",
    rule: "bypass",
  },
  {
    name: "bypasses GET /flags/de.svg",
    method: "GET",
    url: "/flags/de.svg",
    mode: "no-cors",
    rule: "bypass",
  },
  {
    name: "bypasses another origin's assets",
    method: "GET",
    url: "https://example.com/assets/x.js",
    mode: "cors",
    rule: "bypass",
  },
  {
    name: "bypasses POST /leaderboard",
    method: "POST",
    url: "/leaderboard",
    mode: "navigate",
    rule: "bypass",
  },
  {
    name: "answers a navigation to / network first",
    method: "GET",
    url: "/",
    mode: "navigate",
    rule: "network-first",
  },
  {
    name: "answers GET /assets/index-abc.js cache first",
    method: "GET",
    url: "/assets/index-abc.js",
    mode: "cors",
    rule: "cache-first",
  },
])("request rule $name", ({ method, url, mode, rule }) => {
  expect(
    requestRule({ method, url: new URL(url, origin).href, mode }, origin),
  ).toBe(rule);
});

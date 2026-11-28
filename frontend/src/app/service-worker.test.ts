import { expect, it } from "vitest";
import {
  afterControllerChange,
  reloadsOn,
  type Staleness,
  withActiveWorker,
} from "@/app/service-worker";

it.each([
  {
    name: "loaded without a controller, first change: not stale",
    controlled: false,
    changes: 1,
    path: "/",
    stale: false,
    reload: false,
  },
  {
    name: "loaded without a controller, second change: stale",
    controlled: false,
    changes: 2,
    path: "/",
    stale: true,
    reload: true,
  },
  {
    name: "loaded with a controller, first change: stale",
    controlled: true,
    changes: 1,
    path: "/",
    stale: true,
    reload: true,
  },
  {
    name: "stale, target /play/<id>: no reload",
    controlled: true,
    changes: 1,
    path: "/play/0b7c4e1a",
    stale: true,
    reload: false,
  },
  {
    name: "stale, target /leaderboard: reload",
    controlled: true,
    changes: 1,
    path: "/leaderboard",
    stale: true,
    reload: true,
  },
  {
    name: "stale, target /: reload",
    controlled: true,
    changes: 1,
    path: "/",
    stale: true,
    reload: true,
  },
])("staleness $name", ({ controlled, changes, path, stale, reload }) => {
  let s: Staleness = { controlled, stale: false };
  for (let i = 0; i < changes; i++) s = afterControllerChange(s);
  expect(s).toEqual({ controlled: true, stale });
  expect(reloadsOn(s.stale, path)).toBe(reload);
});

it("a hard reload under an active worker turns stale on the next controller change", () => {
  const loaded = withActiveWorker({ controlled: false, stale: false }, true);
  expect(afterControllerChange(loaded)).toEqual({
    controlled: true,
    stale: true,
  });
});

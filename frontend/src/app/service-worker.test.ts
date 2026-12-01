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
    playing: false,
    stale: false,
    reload: false,
  },
  {
    name: "loaded without a controller, second change: stale",
    controlled: false,
    changes: 2,
    playing: false,
    stale: true,
    reload: true,
  },
  {
    name: "loaded with a controller, first change: stale",
    controlled: true,
    changes: 1,
    playing: false,
    stale: true,
    reload: true,
  },
  {
    name: "stale, target a run: no reload",
    controlled: true,
    changes: 1,
    playing: true,
    stale: true,
    reload: false,
  },
  {
    name: "stale, target outside a run: reload",
    controlled: true,
    changes: 1,
    playing: false,
    stale: true,
    reload: true,
  },
])("staleness $name", ({ controlled, changes, playing, stale, reload }) => {
  let s: Staleness = { controlled, stale: false };
  for (let i = 0; i < changes; i++) s = afterControllerChange(s);
  expect(s).toEqual({ controlled: true, stale });
  expect(reloadsOn(s.stale, playing)).toBe(reload);
});

it("a hard reload under an active worker turns stale on the next controller change", () => {
  const loaded = withActiveWorker({ controlled: false, stale: false }, true);
  expect(afterControllerChange(loaded)).toEqual({
    controlled: true,
    stale: true,
  });
});

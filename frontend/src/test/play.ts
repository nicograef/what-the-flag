import { act, screen } from "@testing-library/react";
import { expect, vi } from "vitest";
import {
  fakeRun,
  sampleQuestions,
  type FakeQuestion,
  type FakeRunOptions,
} from "@/test/fake-run";
import { FakeApi } from "@/test/fake-api";
import { renderRoute } from "@/test/render";

export const slow = { timeout: 2000 };

export const touch = { pointerType: "touch", clientX: 50, clientY: 20 };

/** The bodies of every answer sent, in order. */
export function answers(api: FakeApi): unknown[] {
  return api.calls
    .filter((c) => c.route.endsWith("/answers"))
    .map((c) => c.body);
}

export function routeCalls(api: FakeApi, route: string): number {
  return api.calls.filter((c) => c.route === route).length;
}

/** Pins `performance.now()`; the returned setter moves it. */
export function clock(start = 0): (ms: number) => void {
  let now = start;
  vi.spyOn(performance, "now").mockImplementation(() => now);
  return (ms) => {
    now = ms;
  };
}

/** A fake run over `questions`, opened on its first question. */
export async function startPlaying(
  questions: FakeQuestion[] = sampleQuestions,
  options?: FakeRunOptions,
): Promise<
  { api: FakeApi; ids: ReturnType<typeof fakeRun> } & ReturnType<
    typeof renderRoute
  >
> {
  const api = new FakeApi();
  const ids = fakeRun(api, questions, options);
  const rendered = renderRoute(`/play/${ids.runId}`, { api });
  await screen.findByRole("heading", { level: 1 });
  return { api, ids, ...rendered };
}

/** Lets the promises a click set off settle without moving the fake clock. */
export async function settle(): Promise<void> {
  await act(() => vi.advanceTimersByTimeAsync(0));
}

/** Moves the fake timers by `ms` and lets React render what they set off. */
export async function advance(ms: number): Promise<void> {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

/** The player comes back to the tab, which refetches the stale queries. */
export async function refocus(): Promise<void> {
  window.dispatchEvent(new Event("visibilitychange"));
  await advance(100);
}

/** The option named `name` once arming has ended. */
export async function armed(name: string): Promise<HTMLElement> {
  const option = screen.getByRole("button", { name });
  await advance(400);
  expect(option).not.toHaveAttribute("aria-disabled");
  return option;
}

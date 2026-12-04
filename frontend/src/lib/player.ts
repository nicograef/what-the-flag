import { queryOptions, type QueryClient } from "@tanstack/react-query";
import { z } from "zod/mini";
import type { ApiClient } from "@/lib/api";

const startedSchema = z.object({ runId: z.uuid() });

type Started = z.infer<typeof startedSchema>;

/** `fromShare` marks a run started from a share page. */
export function startRun(
  api: ApiClient,
  body: { name: string; fromShare?: boolean },
): Promise<Started> {
  return api.post("/api/runs", startedSchema, body);
}

/** What the server knows of the requester's player; every field is null for an unknown one. */
const meSchema = z.object({
  lastName: z.nullable(z.string()),
  best: z.nullable(z.int().check(z.minimum(0))),
  worldRank: z.nullable(z.int().check(z.minimum(1))),
  worldBest: z.nullable(z.int().check(z.minimum(0))),
});

export type Me = z.infer<typeof meSchema>;

export function fetchMe(api: ApiClient): Promise<Me> {
  return api.get("/api/me", meSchema);
}

export const meKey = ["me"] as const;

/** The requester's player; starting or finishing a run marks it stale. */
export function meQuery(api: ApiClient) {
  return queryOptions({ queryKey: meKey, queryFn: () => fetchMe(api) });
}

/** Marks the player stale without refetching it now. */
export function markMeStale(queryClient: QueryClient): Promise<void> {
  return queryClient.invalidateQueries({
    queryKey: meKey,
    refetchType: "none",
  });
}

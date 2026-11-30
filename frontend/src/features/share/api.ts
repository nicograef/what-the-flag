import { queryOptions } from "@tanstack/react-query";
import { z } from "zod/mini";
import type { ApiClient } from "@/lib/api";

const shareSchema = z.object({
  name: z.string(),
  score: z.int().check(z.minimum(1)),
});

export type Share = z.infer<typeof shareSchema>;

/** The name and score a share link shows; only a finished, visible run with a score above 0 has one, any other is a 404. */
export function getShare(api: ApiClient, shareId: string): Promise<Share> {
  return api.get(`/api/shares/${encodeURIComponent(shareId)}`, shareSchema);
}

/** The share behind `/s/:shareId`. */
export function shareQuery(api: ApiClient, shareId: string) {
  return queryOptions({
    queryKey: ["share", shareId],
    queryFn: () => getShare(api, shareId),
  });
}

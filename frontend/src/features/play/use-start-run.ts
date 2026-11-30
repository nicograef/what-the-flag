import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { meKey, startRun, type Me } from "@/features/play/api";
import { useApiClient } from "@/lib/api";

/** Starts a fresh run under a name and opens it; `fromShare` marks a run started from a share page. */
export function useStartRun(fromShare = false) {
  const api = useApiClient();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (name: string) =>
      startRun(api, fromShare ? { name, fromShare } : { name }),
    onSuccess: async ({ runId }, name) => {
      // The cached name stands in until the refetch, so the home page never shows the previous one.
      queryClient.setQueryData<Me>(
        meKey,
        (old) => old && { ...old, lastName: name },
      );
      void queryClient.invalidateQueries({
        queryKey: meKey,
        refetchType: "none",
      });
      await navigate(`/play/${runId}`);
    },
  });
}

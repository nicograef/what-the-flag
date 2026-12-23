import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "@/lib/api";

const maxRetries = 2;

export function shouldRetry(failureCount: number, error: unknown): boolean {
  if (failureCount >= maxRetries) return false;
  return (
    error instanceof ApiError &&
    (error.code === "network" || error.status >= 500)
  );
}

export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      // Offline, a request fails at once; TanStack's default holds it back and sends it on reconnect.
      queries: {
        retry: shouldRetry,
        networkMode: "always",
        refetchOnReconnect: true,
      },
      mutations: { retry: false, networkMode: "always" },
    },
  });
}

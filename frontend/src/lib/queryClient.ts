import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "./api";

export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 10_000,
        // the record may have been changed in another tab or on another device meanwhile
        refetchOnWindowFocus: true,
        // the server may be this very machine: the browser's "offline" says nothing about it, and a
        // paused request would leave the page waiting without a word
        networkMode: "always",
        refetchOnReconnect: true,
        // a 4xx will not fix itself on retry
        retry: (count, error) =>
          !(
            error instanceof ApiError &&
            error.status >= 400 &&
            error.status < 500
          ) && count < 2,
      },
      mutations: { networkMode: "always" },
    },
  });
}

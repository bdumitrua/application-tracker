import { QueryClientProvider, type QueryClient } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { MemoryRouter } from "react-router";

/** For tests: what a hook returns, with nothing left on the screen to listen: the page is gone */
export function captureHook<T>(client: QueryClient, hook: () => T): T {
  const seen: T[] = [];
  const Probe = () => {
    seen.push(hook());
    return null;
  };
  renderToString(
    createElement(
      MemoryRouter,
      null,
      createElement(QueryClientProvider, { client }, createElement(Probe)),
    ),
  );
  const [value] = seen;
  if (value === undefined) throw new Error("the hook did not run");
  return value;
}

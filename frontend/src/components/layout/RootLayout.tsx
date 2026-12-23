import { useEffect } from "react";
import { Outlet, ScrollRestoration, useMatches } from "react-router";

const APP_NAME = "Отклики";

/** What a route may carry in `handle` */
export type RouteHandle = { title: string };

function hasTitle(handle: unknown): handle is RouteHandle {
  return typeof handle === "object" && handle !== null && "title" in handle;
}

/** Around every page: the tab title and the scroll position */
export function RootLayout() {
  const handle = useMatches().at(-1)?.handle;
  const title = hasTitle(handle) ? `${handle.title} · ${APP_NAME}` : APP_NAME;

  useEffect(() => {
    document.title = title;
  }, [title]);

  return (
    <>
      <Outlet />
      <ScrollRestoration />
    </>
  );
}

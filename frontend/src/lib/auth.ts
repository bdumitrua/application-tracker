// Where sign-in sends the user and where it brings them back

const HOME = "/board";
const LOGIN = "/login";

type Place = { pathname: string; search: string; hash: string };

/** The login page that returns to the given place; the hash carries the hh.ru import data */
export function loginPath({ pathname, search, hash }: Place): string {
  if (pathname === LOGIN) return LOGIN;
  return `${LOGIN}?next=${encodeURIComponent(pathname + search + hash)}`;
}

/**
 * Only a path on this site (`origin`): anything else would let a link send the
 * user elsewhere. The address is read by the URL parser the browser goes by,
 * which drops tabs and line breaks: "/<tab>/evil.example" is another site.
 */
export function safeNext(next: string | null, origin: string): string {
  if (!next?.startsWith("/") || !URL.canParse(next, origin)) return HOME;
  const url = new URL(next, origin);
  return url.origin === origin && url.pathname !== LOGIN ? next : HOME;
}

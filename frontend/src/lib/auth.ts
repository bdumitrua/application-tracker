// Where sign-in sends the user and where it brings them back

const HOME = "/board";
const LOGIN = "/login";

type Place = { pathname: string; search: string; hash: string };

/** The login page that returns to the given place; the hash carries the hh.ru import data */
export function loginPath({ pathname, search, hash }: Place): string {
  if (pathname === LOGIN) return LOGIN;
  return `${LOGIN}?next=${encodeURIComponent(pathname + search + hash)}`;
}

/** Only a path on this site: an absolute or protocol-relative URL would let a link send the user elsewhere */
export function safeNext(next: string | null): string {
  if (
    !next ||
    !next.startsWith("/") ||
    next.startsWith("//") ||
    next.startsWith("/\\")
  )
    return HOME;
  if (
    next === LOGIN ||
    next.startsWith(`${LOGIN}?`) ||
    next.startsWith(`${LOGIN}#`)
  )
    return HOME;
  return next;
}

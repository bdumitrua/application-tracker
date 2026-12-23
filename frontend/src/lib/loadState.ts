// What a screen shows while its queries load, fail or refetch

type Loaded = { data: unknown; error: Error | null };
type Source = Loaded & { isFetching: boolean; isFetchedAfterMount: boolean };

export type EditorState =
  { kind: "loading" } | { kind: "ready" } | { kind: "error"; error: Error };

/** The error that leaves nothing to show; a failed refetch of loaded data is not one */
export function blockingError(...sources: Loaded[]): Error | null {
  return (
    sources.find((source) => source.data === undefined && source.error)
      ?.error ?? null
  );
}

/**
 * Whether an editor may be shown. It opens only over `fresh` data: a copy
 * cached before a change made elsewhere would be saved back over that change.
 * Once open it stays, whatever a background refetch does. The `other` sources
 * only have to be loaded.
 */
export function editorState(
  isOpen: boolean,
  fresh: Source[],
  other: Loaded[],
): EditorState {
  const blocking = blockingError(...fresh, ...other);
  if (blocking) return { kind: "error", error: blocking };
  if ([...fresh, ...other].some((source) => source.data === undefined))
    return { kind: "loading" };
  if (isOpen) return { kind: "ready" };
  const isRefreshing = fresh.some(
    (source) =>
      source.isFetching && (!source.isFetchedAfterMount || source.error),
  );
  if (isRefreshing) return { kind: "loading" };
  const failed = fresh.find((source) => source.error)?.error;
  return failed ? { kind: "error", error: failed } : { kind: "ready" };
}

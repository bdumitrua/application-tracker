import { useSyncExternalStore } from "react";

const listeners = new Set<() => void>();

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  window.addEventListener("storage", listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", listener);
  };
}

/** A UI preference kept in localStorage as JSON (e.g. visible table columns) */
export function useStoredState(
  key: string,
  fallback: string[],
): [string[], (value: string[]) => void] {
  const raw = useSyncExternalStore(subscribe, () =>
    window.localStorage.getItem(key),
  );
  const value = parseList(raw) ?? fallback;
  const setValue = (next: string[]) => {
    window.localStorage.setItem(key, JSON.stringify(next));
    listeners.forEach((listener) => listener());
  };
  return [value, setValue];
}

function parseList(raw: string | null): string[] | null {
  if (!raw) return null;
  try {
    const parsed: unknown = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.map(String) : null;
  } catch {
    // a broken stored value falls back to the default
    return null;
  }
}

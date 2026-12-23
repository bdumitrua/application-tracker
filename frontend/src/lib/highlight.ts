import { HIGHLIGHT_LABELS } from "./labels";
import type { Highlight } from "./types";

// The backend wraps each search match in these two control characters
const MATCH_START = "\u0001";
const MATCH_END = "\u0002";

export type HighlightPart = { text: string; isMatch: boolean };

/** Splits a fragment from the search into plain and matched parts */
export function splitHighlight(fragment: string): HighlightPart[] {
  const [head = "", ...rest] = fragment.split(MATCH_START);
  const parts: HighlightPart[] = [{ text: head, isMatch: false }];
  for (const chunk of rest) {
    const [match = "", after = ""] = chunk.split(MATCH_END);
    parts.push({ text: match, isMatch: true }, { text: after, isMatch: false });
  }
  return parts.filter((part) => part.text !== "");
}

export type HighlightSnippet = { label: string; fragment: string };

/** Up to `limit` snippets from fields not already shown (`skip`) */
export function pickSnippets(
  highlight: Highlight | null,
  limit: number,
  skip: string[] = ["company", "job_title"],
): HighlightSnippet[] {
  if (!highlight) return [];
  const snippets: HighlightSnippet[] = [];
  for (const [key, fragments] of Object.entries(highlight)) {
    if (skip.includes(key)) continue;
    for (const fragment of fragments) {
      snippets.push({ label: HIGHLIGHT_LABELS[key] ?? "Совпадение", fragment });
    }
  }
  return snippets.slice(0, limit);
}

import type { ResumeVersion } from "./types";

export type DiffLine = { kind: "same" | "added" | "removed"; text: string };
export type DiffRow = DiffLine | { kind: "skipped"; count: number };

/** Unchanged lines kept around a change; the rest collapse */
const CONTEXT_LINES = 2;

function splitLines(text: string | null): string[] {
  return text === null || text === "" ? [] : text.split("\n");
}

/** Line diff by the longest common subsequence; removed lines come before added ones */
export function lineDiff(
  before: string | null,
  after: string | null,
): DiffLine[] {
  const a = splitLines(before);
  const b = splitLines(after);
  // lcs(i, j): LCS length of a[i..] and b[j..]
  const table: number[][] = a.map(() => []);
  const lcs = (i: number, j: number) => table[i]?.[j] ?? 0;
  for (let i = a.length - 1; i >= 0; i -= 1) {
    const row = Array.from(b, () => 0);
    for (let j = b.length - 1; j >= 0; j -= 1) {
      row[j] =
        a[i] === b[j]
          ? lcs(i + 1, j + 1) + 1
          : Math.max(lcs(i + 1, j), row[j + 1] ?? 0);
    }
    table[i] = row;
  }

  const lines: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < a.length || j < b.length) {
    const removed = a[i];
    const added = b[j];
    if (removed !== undefined && removed === added) {
      lines.push({ kind: "same", text: removed });
      i += 1;
      j += 1;
    } else if (
      removed !== undefined &&
      (added === undefined || lcs(i + 1, j) >= lcs(i, j + 1))
    ) {
      lines.push({ kind: "removed", text: removed });
      i += 1;
    } else if (added !== undefined) {
      lines.push({ kind: "added", text: added });
      j += 1;
    }
  }
  return lines;
}

/** Keeps CONTEXT_LINES unchanged lines around each change; longer unchanged runs collapse */
export function collapseDiff(lines: DiffLine[]): DiffRow[] {
  const rows: DiffRow[] = [];
  let start = 0;
  while (start < lines.length) {
    const line = lines[start];
    if (line && line.kind !== "same") {
      rows.push(line);
      start += 1;
      continue;
    }
    let end = start;
    while (lines[end]?.kind === "same") end += 1;
    const head = start > 0 ? CONTEXT_LINES : 0;
    const tail = end < lines.length ? CONTEXT_LINES : 0;
    const hidden = end - start - head - tail;
    // a single hidden line takes as much room as its marker: show it instead
    if (hidden > 1) {
      rows.push(
        ...lines.slice(start, start + head),
        { kind: "skipped", count: hidden },
        ...lines.slice(end - tail, end),
      );
    } else {
      rows.push(...lines.slice(start, end));
    }
    start = end;
  }
  return rows;
}

/** What a version changed against the previous one, as short labels */
export function versionChanges(
  previous: ResumeVersion | undefined,
  version: ResumeVersion,
): string[] {
  if (previous === undefined) return ["создано"];
  const changes: string[] = [];
  if (previous.name !== version.name) changes.push("название");
  if (previous.url !== version.url) changes.push("ссылка");
  if (previous.text !== version.text) changes.push("текст");
  const previousIds = new Set(previous.files.map((file) => file.id));
  const currentIds = new Set(version.files.map((file) => file.id));
  for (const file of version.files) {
    if (!previousIds.has(file.id)) changes.push(`+ ${file.name}`);
  }
  for (const file of previous.files) {
    if (!currentIds.has(file.id)) changes.push(`− ${file.name}`);
  }
  return changes;
}

/** "v3 · 12 нояб. 2026 г.", the date in the browser's zone */
export function versionLabel(number: number, createdAt: string): string {
  const date = new Date(createdAt).toLocaleDateString("ru-RU", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  return `v${number} · ${date}`;
}

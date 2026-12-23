/**
 * After a save, gives each new draft row (no id yet) the id of the saved row
 * with the same content, so the next save updates it instead of recreating
 * it. A row edited while the save was in flight finds no match and stays new.
 */
export function adoptSavedIds<
  T extends { id?: number },
  S extends { id?: number },
>(draft: T[], saved: S[], isSame: (draftRow: T, savedRow: S) => boolean): T[] {
  const taken = new Set(
    draft.flatMap((row) => (row.id === undefined ? [] : [row.id])),
  );
  return draft.map((row) => {
    if (row.id !== undefined) return row;
    const match = saved.find(
      (candidate) =>
        candidate.id !== undefined &&
        !taken.has(candidate.id) &&
        isSame(row, candidate),
    );
    if (match?.id === undefined) return row;
    taken.add(match.id);
    // id first, the order the forms build rows in, so the saved JSON matches
    return { id: match.id, ...row };
  });
}

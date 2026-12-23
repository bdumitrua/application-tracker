/** What a finished inline edit saves; null after Escape, for a blank or an unchanged name */
export function nameToSave(
  text: string,
  saved: string,
  isReverted: boolean,
): string | null {
  const name = text.trim();
  return isReverted || name === "" || name === saved ? null : name;
}

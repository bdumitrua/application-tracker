/**
 * What a number field shows: the typed text as it is (null when nobody types),
 * else the stored number. Writing the number back on every key would turn
 * "1.0" into "1" before the user gets to "1.05".
 */
export function shownNumber(text: string | null, value: number | null): string {
  if (text !== null) return text;
  return value === null ? "" : String(value);
}

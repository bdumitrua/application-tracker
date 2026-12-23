/** The record id of a page path; null for anything but a positive integer */
export function parseRecordId(value: string | undefined): number | null {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : null;
}

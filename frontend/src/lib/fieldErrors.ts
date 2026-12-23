/** The first message on a field or on anything inside it: "reminders.1" finds "reminders.1.at", not "reminders.12" */
export function errorAt(
  errors: Record<string, string>,
  path: string,
): string | undefined {
  return Object.entries(errors).find(
    ([key]) => key === path || key.startsWith(`${path}.`),
  )?.[1];
}

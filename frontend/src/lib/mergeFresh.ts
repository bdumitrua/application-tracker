import type { FieldValues } from "./types";

export type WithFields = { field_values: FieldValues };

/** They only make sense together: contacts of one company never go with another */
const LINKED = ["application_id", "company_id", "contact_ids"];

const isSame = (a: unknown, b: unknown) =>
  JSON.stringify(a) === JSON.stringify(b);

/** Whether only the server changed the keys: then its values are taken, else the draft's stay */
function isOnlyServerChange<T extends object>(
  keys: (keyof T)[],
  { draft, base, fresh }: { draft: T; base: T; fresh: T },
): boolean {
  const changed = (value: T) =>
    keys.some((key) => !isSame(value[key], base[key]));
  return changed(fresh) && !changed(draft);
}

function mergeFieldValues(
  draft: FieldValues,
  fresh: FieldValues,
  normalized: { draft: FieldValues; base: FieldValues; fresh: FieldValues },
): FieldValues {
  const merged = { ...draft };
  for (const id of new Set([...Object.keys(draft), ...Object.keys(fresh)])) {
    if (!isOnlyServerChange([id], normalized)) continue;
    const value = fresh[id];
    if (value === undefined) delete merged[id];
    else merged[id] = value;
  }
  return merged;
}

/**
 * The draft of an open form once the server has a newer record: fields the
 * user did not touch follow it, the ones they changed stay. `base` is what the
 * draft is compared with, already normalized.
 */
export function mergeFresh<T extends WithFields>(
  draft: T,
  base: T,
  fresh: T,
  normalize: (value: T) => T,
): T {
  const normalized = { draft: normalize(draft), base, fresh: normalize(fresh) };
  const merged = { ...draft };
  const keys = (Object.keys(fresh) as (keyof T)[]).filter(
    (key) => key !== "field_values",
  );
  const linked = keys.filter((key) => LINKED.includes(String(key)));
  for (const key of keys) {
    const together = linked.includes(key) ? linked : [key];
    if (isOnlyServerChange(together, normalized)) merged[key] = fresh[key];
  }
  merged.field_values = mergeFieldValues(
    draft.field_values,
    fresh.field_values,
    {
      draft: normalized.draft.field_values,
      base: normalized.base.field_values,
      fresh: normalized.fresh.field_values,
    },
  );
  return merged;
}

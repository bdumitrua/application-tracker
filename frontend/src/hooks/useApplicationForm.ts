import { toInput } from "@/lib/applicationDraft";
import type { ApplicationInput } from "@/lib/types";
import { useRecordForm, type RecordForm } from "./useRecordForm";

/** Draft of the application form; `initial` is read once (remount to reset) */
export function useApplicationForm(initial: ApplicationInput) {
  return useRecordForm(initial, toInput);
}

export type ApplicationForm = RecordForm<ApplicationInput>;

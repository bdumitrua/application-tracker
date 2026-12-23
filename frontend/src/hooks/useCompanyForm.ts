import { toCompanyInput } from "@/lib/companyDraft";
import type { CompanyInput } from "@/lib/types";
import { useRecordForm, type RecordForm } from "./useRecordForm";

/** Draft of the company form; `initial` is read once (remount to reset) */
export function useCompanyForm(initial: CompanyInput) {
  return useRecordForm(initial, toCompanyInput);
}

export type CompanyForm = RecordForm<CompanyInput>;

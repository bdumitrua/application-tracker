import { contactErrorPath, toCompanyInput } from "@/lib/companyDraft";
import type { CompanyInput } from "@/lib/types";
import { useRecordForm, type RecordForm } from "./useRecordForm";

/** Draft of the company form over the record `initial` was made from */
export function useCompanyForm(initial: CompanyInput) {
  const form = useRecordForm(initial, toCompanyInput);
  return {
    ...form,
    /** called by the save that failed, so the draft here is the one it sent */
    showErrors: (error: unknown) =>
      form.showErrors(error, (path) =>
        contactErrorPath(path, form.draft.contacts),
      ),
  };
}

export type CompanyForm = RecordForm<CompanyInput>;

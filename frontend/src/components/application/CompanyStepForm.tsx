import { ArrowRight, LoaderCircle } from "lucide-react";
import { useState } from "react";
import { useCompanyForm } from "@/hooks/useCompanyForm";
import { errorMessage } from "@/lib/api";
import { fieldsOf } from "@/lib/applicationDraft";
import { useSaveCompany } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { CompanyInput, Dictionaries } from "@/lib/types";
import { CompanyMainSection } from "../company/CompanyMainSection";
import { CompanyTextsSection } from "../company/CompanyTextsSection";
import { ContactsSection } from "../company/ContactsSection";
import { Button } from "../ui/Button";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { UnsavedChangesDialog } from "../ui/UnsavedChangesDialog";
import { CustomFieldsSection } from "./CustomFieldsSection";

type Props = {
  initial: CompanyInput;
  /** null for a new company */
  companyId: number | null;
  dictionaries: Dictionaries;
  countries: string[];
  onBack: () => void;
  onDone: (companyId: number) => void;
};

/** Step 1, second half: check or fill in the company, then go on */
export function CompanyStepForm({
  initial,
  companyId,
  dictionaries,
  countries,
  onBack,
  onDone,
}: Props) {
  const form = useCompanyForm(initial);
  const save = useSaveCompany(companyId);
  const [isAsking, setIsAsking] = useState(false);

  const handleNext = () => {
    if (companyId !== null && !form.isDirty) return onDone(companyId);
    save.mutate(form.input, {
      onSuccess: (saved) => onDone(saved.id),
      onError: (error) => {
        form.showErrors(error);
        toast.error(errorMessage(error));
      },
    });
  };

  return (
    <div className="flex flex-col gap-4">
      <CompanyMainSection form={form} countries={countries} />
      <ContactsSection form={form} />
      <CustomFieldsSection
        form={form}
        fields={fieldsOf(dictionaries, "company")}
      />
      <CompanyTextsSection form={form} />
      <div className="flex items-center justify-between gap-2">
        <Button
          variant="ghost"
          onClick={() => (form.isDirty ? setIsAsking(true) : onBack())}
        >
          Другая компания
        </Button>
        <Button
          variant="primary"
          disabled={save.isPending || form.input.name === ""}
          onClick={handleNext}
        >
          {save.isPending ? <LoaderCircle className="animate-spin" /> : null}
          {companyId === null || form.isDirty ? "Сохранить и далее" : "Далее"}
          <ArrowRight />
        </Button>
      </div>
      <UnsavedChangesDialog isDirty={form.isDirty} />
      <ConfirmDialog
        isOpen={isAsking}
        onOpenChange={setIsAsking}
        title="Выбрать другую компанию?"
        description="Несохранённые изменения пропадут."
        confirmLabel="Выбрать другую"
        onConfirm={onBack}
      />
    </div>
  );
}

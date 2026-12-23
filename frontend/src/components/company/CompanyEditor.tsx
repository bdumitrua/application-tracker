import { useCompanyForm } from "@/hooks/useCompanyForm";
import { useNavigateFromPage } from "@/hooks/useNavigateFromPage";
import { useSaveShortcut } from "@/hooks/useSaveShortcut";
import { errorMessage } from "@/lib/api";
import { fieldsOf } from "@/lib/applicationDraft";
import { draftFromCompany, isSameContact } from "@/lib/companyDraft";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useDeleteCompany, useSaveCompany } from "@/lib/queries";
import { adoptSavedIds } from "@/lib/savedIds";
import { toast } from "@/lib/toast";
import type { Company, CompanyInput, Dictionaries } from "@/lib/types";
import { ActionsBlock } from "../actions/ActionsBlock";
import { CommentsPanel } from "../application/CommentsPanel";
import { CustomFieldsSection } from "../application/CustomFieldsSection";
import { CancelLink } from "../ui/CancelLink";
import { DeleteRecordButton } from "../ui/DeleteRecordButton";
import { EditorHeader } from "../ui/EditorHeader";
import { CompanyApplications } from "./CompanyApplications";
import { CompanyMainSection } from "./CompanyMainSection";
import { CompanyTextsSection } from "./CompanyTextsSection";
import { ContactsSection } from "./ContactsSection";

type Props = {
  initial: CompanyInput;
  dictionaries: Dictionaries;
  countries: string[];
  /** null while creating */
  company: Company | null;
};

export function CompanyEditor({
  initial,
  dictionaries,
  countries,
  company,
}: Props) {
  const navigate = useNavigateFromPage();
  const form = useCompanyForm(initial);
  const save = useSaveCompany(company?.id ?? null);
  const remove = useDeleteCompany();
  const canSave = form.isDirty && !save.isPending;
  useSaveShortcut();

  const handleSave = () => {
    if (!canSave) return;
    const input = form.input;
    save.mutate(input, {
      onSuccess: (saved) => {
        form.markSaved(input, draftFromCompany(saved), (value) => ({
          ...value,
          contacts: adoptSavedIds(
            value.contacts,
            saved.contacts,
            isSameContact,
          ),
        }));
        if (company) toast.success("Сохранено");
        else
          navigate(`/companies/${saved.id}`, { replace: true, ...AFTER_SAVE });
      },
      onError: (error) => {
        form.showErrors(error);
        toast.error(errorMessage(error));
      },
    });
  };

  const handleDelete = (id: number) =>
    remove.mutateAsync(id).then(
      () => {
        toast.success("Компания удалена");
        navigate("/companies", AFTER_SAVE);
        return true;
      },
      (error: unknown) => {
        toast.error(errorMessage(error));
        return false;
      },
    );

  return (
    <div className="flex min-h-full flex-col">
      <EditorHeader
        title={company ? company.name : "Новая компания"}
        subtitle={null}
        save={{
          isNew: company === null,
          isDirty: form.isDirty,
          canSave,
          isSaving: save.isPending,
          onSave: handleSave,
        }}
        actions={
          company ? (
            <DeleteRecordButton
              label="Удалить компанию"
              title={`Удалить «${company.name}»?`}
              description={
                company.applications_count > 0
                  ? "У компании есть отклики — сначала удалите их."
                  : "Она пропадёт из списка компаний и поиска."
              }
              isPending={remove.isPending}
              onConfirm={() => handleDelete(company.id)}
            />
          ) : (
            <CancelLink href="/companies" />
          )
        }
      />
      <div className="mx-auto grid w-full max-w-7xl gap-4 px-4 py-4 md:px-6 md:py-6 lg:grid-cols-[minmax(0,1fr)_minmax(320px,400px)]">
        <div className="flex min-w-0 flex-col gap-4">
          <CompanyMainSection form={form} countries={countries} />
          <ContactsSection form={form} />
          <CustomFieldsSection
            form={form}
            fields={fieldsOf(dictionaries, "company")}
          />
          <CompanyTextsSection form={form} />
        </div>
        <div className="flex min-w-0 flex-col gap-4">
          {company ? (
            <>
              <CompanyApplications
                companyId={company.id}
                applications={company.applications}
                statuses={dictionaries.statuses}
              />
              <ActionsBlock
                query={{ company_id: company.id }}
                newParams={`company=${company.id}`}
              />
              <CommentsPanel
                owner={{ kind: "company", id: company.id }}
                comments={company.comments}
              />
            </>
          ) : null}
        </div>
      </div>
    </div>
  );
}

import { useApplicationForm } from "@/hooks/useApplicationForm";
import { useNavigateFromPage } from "@/hooks/useNavigateFromPage";
import { useSaveShortcut } from "@/hooks/useSaveShortcut";
import { errorMessage } from "@/lib/api";
import { draftFromApplication, fieldsOf } from "@/lib/applicationDraft";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useDeleteApplication, useSaveApplication } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { Application, ApplicationInput, Dictionaries } from "@/lib/types";
import { ActionsBlock } from "../actions/ActionsBlock";
import { CancelLink } from "../ui/CancelLink";
import { DeleteRecordButton } from "../ui/DeleteRecordButton";
import { EditorHeader } from "../ui/EditorHeader";
import { CommentsPanel } from "./CommentsPanel";
import { CompanyBlock } from "./CompanyBlock";
import { CustomFieldsSection } from "./CustomFieldsSection";
import { MainSection } from "./MainSection";
import { ResponseSection } from "./ResponseSection";
import { TermsSection } from "./TermsSection";
import { TextsSection } from "./TextsSection";

type Props = {
  initial: ApplicationInput;
  dictionaries: Dictionaries;
  /** null while creating */
  application: Application | null;
};

export function ApplicationEditor({
  initial,
  dictionaries,
  application,
}: Props) {
  const navigate = useNavigateFromPage();
  const form = useApplicationForm(initial);
  const save = useSaveApplication(application?.id ?? null);
  const remove = useDeleteApplication();
  const canSave = form.isDirty && !save.isPending;
  useSaveShortcut();

  const handleSave = () => {
    if (!canSave) return;
    const input = form.input;
    save.mutate(input, {
      onSuccess: (saved) => {
        form.markSaved(input, draftFromApplication(saved));
        if (application) toast.success("Сохранено");
        else
          navigate(`/applications/${saved.id}`, {
            replace: true,
            ...AFTER_SAVE,
          });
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
        toast.success("Отклик удалён");
        navigate("/board", AFTER_SAVE);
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
        title={application ? application.company.name : "Новый отклик"}
        subtitle={application ? form.draft.job_title : "Шаг 2 из 2 · вакансия"}
        save={{
          isNew: application === null,
          isDirty: form.isDirty,
          canSave,
          isSaving: save.isPending,
          onSave: handleSave,
        }}
        actions={
          application ? (
            <DeleteRecordButton
              label="Удалить отклик"
              title="Удалить отклик?"
              description="Он пропадёт с доски, из таблицы и поиска."
              isPending={remove.isPending}
              onConfirm={() => handleDelete(application.id)}
            />
          ) : (
            <CancelLink href="/board" />
          )
        }
      />
      <div className="mx-auto grid w-full max-w-7xl gap-4 px-4 py-4 md:px-6 md:py-6 lg:grid-cols-[minmax(0,1fr)_minmax(320px,400px)]">
        <div className="flex min-w-0 flex-col gap-4">
          <CompanyBlock form={form} />
          <MainSection form={form} statuses={dictionaries.statuses} />
          <TermsSection form={form} />
          <ResponseSection
            form={form}
            dictionaries={dictionaries}
            sent={application?.resumes ?? []}
          />
          <CustomFieldsSection
            form={form}
            fields={fieldsOf(dictionaries, "application")}
          />
        </div>
        <div className="flex min-w-0 flex-col gap-4">
          <TextsSection form={form} />
          {application ? (
            <>
              <ActionsBlock
                query={{ application: application.id }}
                newParams={`application=${application.id}`}
              />
              <CommentsPanel
                owner={{ kind: "application", id: application.id }}
                comments={application.comments}
              />
            </>
          ) : null}
        </div>
      </div>
    </div>
  );
}

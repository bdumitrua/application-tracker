import { useActionForm } from "@/hooks/useActionForm";
import { useNavigateFromPage } from "@/hooks/useNavigateFromPage";
import { useSaveShortcut } from "@/hooks/useSaveShortcut";
import { useTaskFiles } from "@/hooks/useTaskFiles";
import { actionFields, draftFromAction } from "@/lib/actionDraft";
import { errorMessage } from "@/lib/api";
import { ACTION_TYPE_LABELS } from "@/lib/labels";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import {
  useCompanyOptions,
  useDeleteAction,
  useSaveAction,
} from "@/lib/queries";
import { isSameReminder } from "@/lib/reminders";
import { adoptSavedIds } from "@/lib/savedIds";
import { toast } from "@/lib/toast";
import type { Action, ActionInput, Dictionaries, Settings } from "@/lib/types";
import { CustomFieldsSection } from "../application/CustomFieldsSection";
import { FormSection } from "../application/FormSection";
import { CancelLink } from "../ui/CancelLink";
import { DeleteRecordButton } from "../ui/DeleteRecordButton";
import { EditorHeader } from "../ui/EditorHeader";
import { ActionBindingSection } from "./ActionBindingSection";
import { ActionMainSection } from "./ActionMainSection";
import { ActionWhenSection } from "./ActionWhenSection";
import { InterviewFields } from "./InterviewFields";
import { RecurrenceSection } from "./RecurrenceSection";
import { RemindersSection } from "./RemindersSection";
import { TaskFields } from "./TaskFields";

type Props = {
  initial: ActionInput;
  dictionaries: Dictionaries;
  settings: Settings;
  /** null while creating */
  action: Action | null;
};

export function ActionEditor({
  initial,
  dictionaries,
  settings,
  action,
}: Props) {
  const navigate = useNavigateFromPage();
  const companies = useCompanyOptions();
  const companyNameOf = (id: number | null) =>
    companies.data?.companies.find((c) => c.id === id)?.name ?? null;
  const form = useActionForm(
    initial,
    { settings, dictionaries },
    action === null,
    companyNameOf,
  );
  const save = useSaveAction(action?.id ?? null);
  const remove = useDeleteAction();
  const files = useTaskFiles(action?.id ?? null, action?.files ?? []);
  const isTestTask = form.draft.type === "test_task";
  // files picked for a new test task wait for the first save
  const isDirty = form.isDirty || (isTestTask && files.hasPending);
  const canSave = isDirty && !save.isPending && !files.isBusy;
  const fields = actionFields(dictionaries, form.draft.type);
  useSaveShortcut();

  const handleSave = () => {
    if (!canSave) return;
    const input = form.input;
    const fieldIds = new Set(fields.map((f) => String(f.id)));
    save.mutate(
      {
        ...input,
        // progress changes go through its own request and may be newer than the draft
        progress: action?.progress ?? "planned",
        // values of fields that do not apply to the chosen type are dropped
        field_values: Object.fromEntries(
          Object.entries(input.field_values).filter(([id]) => fieldIds.has(id)),
        ),
      },
      {
        onSuccess: async (saved) => {
          form.markSaved(input, draftFromAction(saved), (value) => ({
            ...value,
            reminders: adoptSavedIds(
              value.reminders,
              saved.reminders,
              isSameReminder,
            ),
          }));
          toast.success("Задача сохранена");
          if (action) return;
          if (isTestTask) await files.uploadPending(saved.id);
          navigate(`/actions/${saved.id}`, { replace: true, ...AFTER_SAVE });
        },
        onError: (error) => {
          form.showErrors(error);
          toast.error(errorMessage(error));
        },
      },
    );
  };

  const handleDelete = (id: number) =>
    remove.mutateAsync(id).then(
      () => {
        toast.success("Задача удалена");
        navigate("/actions", AFTER_SAVE);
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
        title={action ? form.draft.title || "Задача" : "Новая задача"}
        subtitle={ACTION_TYPE_LABELS[form.draft.type]}
        save={{
          isNew: action === null,
          isDirty,
          canSave,
          isSaving: save.isPending,
          onSave: handleSave,
        }}
        actions={
          action ? (
            <DeleteRecordButton
              label="Удалить задачу"
              title="Удалить задачу?"
              description={
                action.recurrence
                  ? "Удалится только эта задача, повтор прекратится."
                  : "Оно пропадёт с доски и из календаря."
              }
              isPending={remove.isPending}
              onConfirm={() => handleDelete(action.id)}
            />
          ) : (
            <CancelLink href="/actions" />
          )
        }
      />
      <div className="mx-auto grid w-full max-w-7xl gap-4 px-4 py-4 md:px-6 md:py-6 lg:grid-cols-[minmax(0,1fr)_minmax(320px,420px)]">
        <div className="flex min-w-0 flex-col gap-4">
          <ActionMainSection form={form} action={action} />
          <ActionWhenSection form={form} />
          {form.draft.type === "other" ? null : (
            <FormSection title="Детали">
              {form.draft.type === "interview" ? (
                <InterviewFields form={form} />
              ) : (
                <TaskFields form={form} files={files} />
              )}
            </FormSection>
          )}
          <ActionBindingSection form={form} />
          <CustomFieldsSection form={form} fields={fields} />
        </div>
        <div className="flex min-w-0 flex-col gap-4">
          <RemindersSection
            form={form}
            allDayTime={settings.all_day_reminder_time}
            sentIds={(action?.reminders ?? [])
              .filter((r) => r.sent_at !== null)
              .map((r) => r.id)}
          />
          <RecurrenceSection form={form} />
        </div>
      </div>
    </div>
  );
}

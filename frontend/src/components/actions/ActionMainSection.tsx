import type { ActionForm } from "@/hooks/useActionForm";
import { useActionProgress } from "@/hooks/useActionProgress";
import { ACTION_PROGRESS_LABELS, ACTION_TYPE_LABELS } from "@/lib/labels";
import { ACTION_PROGRESSES, ACTION_TYPES, type Action } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Textarea } from "../ui/Textarea";
import { ActionTypeBadge } from "./ActionTypeBadge";

type Props = { form: ActionForm; action: Action | null };

/** Type, title, progress, and notes */
export function ActionMainSection({ form, action }: Props) {
  const { draft, errors, set } = form;
  const { setProgress, pendingId } = useActionProgress();

  return (
    <FormSection title="Задача">
      <div className="flex flex-col gap-4">
        <Field label="Тип" error={errors.type}>
          <div className="flex flex-wrap gap-1.5">
            {ACTION_TYPES.map((type) => (
              <Chip
                key={type}
                isActive={draft.type === type}
                onClick={() => form.changeType(type)}
              >
                <ActionTypeBadge type={type} className="-ml-1.5 px-1" />
                {ACTION_TYPE_LABELS[type]}
              </Chip>
            ))}
          </div>
        </Field>
        <Field label="Заголовок *" error={errors.title}>
          <Input
            value={draft.title}
            onChange={(e) => set("title", e.target.value)}
            aria-invalid={Boolean(errors.title)}
            placeholder="Например, обновить резюме"
          />
        </Field>
        {action ? (
          <Field
            label="Состояние"
            hint="Меняется сразу, без кнопки «Сохранить»"
          >
            <div className="flex flex-wrap gap-1.5">
              {ACTION_PROGRESSES.map((progress) => (
                <Chip
                  key={progress}
                  isActive={action.progress === progress}
                  disabled={pendingId !== null}
                  onClick={() => setProgress(action.id, progress)}
                >
                  {ACTION_PROGRESS_LABELS[progress]}
                </Chip>
              ))}
            </div>
          </Field>
        ) : null}
        <Field label="Заметки" error={errors.notes}>
          <Textarea
            value={draft.notes ?? ""}
            onChange={(e) => set("notes", e.target.value)}
            placeholder="Что подготовить, о чём спросить…"
          />
        </Field>
      </div>
    </FormSection>
  );
}

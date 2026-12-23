import { Pencil, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { pluralize } from "@/lib/format";
import {
  ACTION_TYPE_LABELS,
  FIELD_SCOPE_WORDS,
  FIELD_TYPE_LABELS,
} from "@/lib/labels";
import { useDictionaryMutations } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { CustomField, FieldScope } from "@/lib/types";
import { Button } from "../ui/Button";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { FieldDialog } from "./FieldDialog";
import { SettingsSection } from "./SettingsSection";
import { SortableRows } from "./SortableRows";

type Props = { scope: FieldScope; fields: CustomField[] };

/** "new" opens the dialog for a new field */
type Editing = CustomField | "new" | null;

export function FieldSettings({ scope, fields }: Props) {
  const words = FIELD_SCOPE_WORDS[scope];
  const [editing, setEditing] = useState<Editing>(null);
  const [deleting, setDeleting] = useState<CustomField | null>(null);
  const { remove, reorder } = useDictionaryMutations("custom-fields");
  const onError = (error: unknown) => toast.error(errorMessage(error));

  return (
    <SettingsSection
      title={words.title}
      description={words.description}
      action={
        <Button size="sm" variant="primary" onClick={() => setEditing("new")}>
          <Plus />
          Поле
        </Button>
      }
    >
      {fields.length === 0 ? (
        <p className="text-sm text-fg-subtle">Полей пока нет.</p>
      ) : (
        <SortableRows
          items={fields}
          onReorder={(ids) => reorder.mutate(ids, { onError })}
          renderRow={(field) => (
            <>
              <button
                type="button"
                onClick={() => setEditing(field)}
                className="min-w-0 flex-1 px-1 text-left"
              >
                <span className="block truncate text-sm">{field.name}</span>
                <span className="block truncate text-xs text-fg-subtle">
                  {FIELD_TYPE_LABELS[field.type]}
                  {field.action_types.length > 0
                    ? ` · ${field.action_types.map((t) => ACTION_TYPE_LABELS[t]).join(", ")}`
                    : ""}
                  {field.options.length > 0
                    ? ` · ${field.options.map((o) => o.label).join(", ")}`
                    : ""}
                </span>
              </button>
              {field.is_default ? (
                <span className="hidden shrink-0 rounded-full bg-accent/15 px-2 py-0.5 text-xs text-accent sm:inline">
                  по умолчанию
                </span>
              ) : null}
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Изменить"
                onClick={() => setEditing(field)}
              >
                <Pencil />
              </Button>
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Удалить"
                onClick={() => setDeleting(field)}
              >
                <Trash2 />
              </Button>
            </>
          )}
        />
      )}
      {editing !== null ? (
        <FieldDialog
          key={editing === "new" ? "new" : editing.id}
          field={editing === "new" ? null : editing}
          scope={scope}
          onClose={() => setEditing(null)}
        />
      ) : null}
      <ConfirmDialog
        isOpen={deleting !== null}
        onOpenChange={(isOpen) => !isOpen && setDeleting(null)}
        title={`Удалить поле «${deleting?.name ?? ""}»?`}
        description={
          deleting && deleting.values_count > 0
            ? `Оно заполнено в ${deleting.values_count} ${pluralize(deleting.values_count, words.inOne, words.inPlural, words.inPlural)} — значения удалятся.`
            : "Значений у поля нет."
        }
        isPending={remove.isPending}
        onConfirm={() =>
          deleting &&
          remove.mutate(deleting.id, {
            onSuccess: () => setDeleting(null),
            onError,
          })
        }
      />
    </SettingsSection>
  );
}

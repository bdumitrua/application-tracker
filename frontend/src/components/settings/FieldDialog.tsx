import { Checkbox } from "radix-ui";
import { Check } from "lucide-react";
import { useFieldDraft } from "@/hooks/useFieldDraft";
import { errorMessage } from "@/lib/api";
import { pluralize } from "@/lib/format";
import { toggleValue } from "@/lib/filters";
import {
  ACTION_TYPE_LABELS,
  FIELD_SCOPE_WORDS,
  FIELD_TYPE_LABELS,
} from "@/lib/labels";
import { useDictionaryMutations } from "@/lib/queries";
import { toast } from "@/lib/toast";
import {
  ACTION_TYPES,
  FIELD_TYPES,
  type CustomField,
  type FieldScope,
} from "@/lib/types";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { OptionsEditor } from "./OptionsEditor";

type Props = {
  field: CustomField | null;
  scope: FieldScope;
  onClose: () => void;
};

/** Create or edit a field of the catalog; mount it fresh for every field */
export function FieldDialog({ field, scope, onClose }: Props) {
  const draft = useFieldDraft(field, scope);
  const words = FIELD_SCOPE_WORDS[field?.scope ?? scope];
  const { create, update } = useDictionaryMutations("custom-fields");
  const isTypeLocked = (field?.values_count ?? 0) > 0;
  const isPending = create.isPending || update.isPending;

  const handleSave = () => {
    const options = {
      onSuccess: () => {
        toast.success("Поле сохранено");
        onClose();
      },
      onError: (error: unknown) => toast.error(errorMessage(error)),
    };
    if (field) update.mutate({ id: field.id, payload: draft.input }, options);
    else create.mutate(draft.input, options);
  };

  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => !isOpen && onClose()}
      title={field ? "Поле" : "Новое поле"}
      className="sm:max-w-lg"
    >
      <div className="flex flex-col gap-4">
        <Field label="Название">
          <Input
            value={draft.name}
            onChange={(e) => draft.setName(e.target.value)}
            autoFocus
            placeholder="Например, Стек"
          />
        </Field>
        <Field
          label="Тип"
          hint={
            isTypeLocked
              ? `Тип не меняется: поле заполнено в ${field?.values_count} ${words.inPlural}`
              : undefined
          }
        >
          <div className="flex flex-wrap gap-1.5">
            {FIELD_TYPES.map((type) => (
              <Chip
                key={type}
                isActive={draft.type === type}
                disabled={isTypeLocked && draft.type !== type}
                onClick={() => draft.setType(type)}
                className="disabled:opacity-40"
              >
                {FIELD_TYPE_LABELS[type]}
              </Chip>
            ))}
          </div>
        </Field>
        {draft.isChoice ? (
          <Field label="Варианты">
            <OptionsEditor draft={draft} />
          </Field>
        ) : null}
        {(field?.scope ?? scope) === "action" ? (
          <Field label="Для типов" hint="Ничего не выбрано — для всех типов">
            <div className="flex flex-wrap gap-1.5">
              {ACTION_TYPES.map((type) => (
                <Chip
                  key={type}
                  isActive={draft.actionTypes.includes(type)}
                  onClick={() =>
                    draft.setActionTypes(toggleValue(draft.actionTypes, type))
                  }
                >
                  {ACTION_TYPE_LABELS[type]}
                </Chip>
              ))}
            </div>
          </Field>
        ) : null}
        <label className="flex cursor-pointer items-start gap-2.5 text-sm">
          <Checkbox.Root
            checked={draft.isDefault}
            onCheckedChange={(checked) => draft.setIsDefault(checked === true)}
            className="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-md border border-border-strong bg-surface-2 data-[state=checked]:border-accent data-[state=checked]:bg-accent"
          >
            <Checkbox.Indicator>
              <Check className="size-3.5 text-accent-fg" />
            </Checkbox.Indicator>
          </Checkbox.Root>
          <span>
            {words.addTo}
            <span className="block text-xs text-fg-subtle">
              В остальные — вручную, кнопкой «Добавить поле»
            </span>
          </span>
        </label>
        {draft.removedUsage > 0 ? (
          <p className="rounded-lg bg-danger/10 px-3 py-2 text-sm text-danger">
            Удалённые варианты выбраны в {draft.removedUsage}{" "}
            {pluralize(
              draft.removedUsage,
              words.inOne,
              words.inPlural,
              words.inPlural,
            )}{" "}
            — там значение очистится.
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onClose}>
            Отмена
          </Button>
          <Button
            variant="primary"
            disabled={!draft.isValid || isPending}
            onClick={handleSave}
          >
            Сохранить
          </Button>
        </div>
      </div>
    </Dialog>
  );
}

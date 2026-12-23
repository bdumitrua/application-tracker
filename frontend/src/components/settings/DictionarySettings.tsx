import { Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { pluralize } from "@/lib/format";
import { useDictionaryMutations } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { DictionaryItem, StageColor } from "@/lib/types";
import { Button } from "../ui/Button";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { Input } from "../ui/Input";
import { ColorPicker } from "./ColorPicker";
import { InlineName } from "./InlineName";
import { SettingsSection } from "./SettingsSection";
import { SortableRows } from "./SortableRows";

type Row = DictionaryItem & { color?: StageColor };

type Props = {
  kind: "stages" | "sources";
  title: string;
  description: string;
  items: Row[];
  /** what deleting a used entry does, shown in the confirmation */
  deleteNote: string;
};

/** Statuses and sources: add, rename, recolor, reorder, delete */
export function DictionarySettings({
  kind,
  title,
  description,
  items,
  deleteNote,
}: Props) {
  const { create, update, remove, reorder } = useDictionaryMutations(kind);
  const [newName, setNewName] = useState("");
  const [deleting, setDeleting] = useState<Row | null>(null);
  const onError = (error: unknown) => toast.error(errorMessage(error));
  const payload = (name: string, color: StageColor = "slate") =>
    kind === "stages" ? { name, color } : { name };

  const handleAdd = () => {
    const name = newName.trim();
    if (name === "") return;
    create.mutate(payload(name), { onSuccess: () => setNewName(""), onError });
  };

  const rename = async (item: Row, name: string) => {
    try {
      await update.mutateAsync({
        id: item.id,
        payload: payload(name, item.color),
      });
      return true;
    } catch (error) {
      onError(error);
      return false;
    }
  };

  const usage = (count: number) =>
    `${count} ${pluralize(count, "отклик", "отклика", "откликов")}`;

  return (
    <SettingsSection title={title} description={description}>
      <SortableRows
        items={items}
        onReorder={(ids) => reorder.mutate(ids, { onError })}
        renderRow={(item) => (
          <>
            {item.color ? (
              <ColorPicker
                value={item.color}
                onChange={(color) =>
                  update.mutate(
                    { id: item.id, payload: { name: item.name, color } },
                    { onError },
                  )
                }
              />
            ) : null}
            <InlineName
              label="Название"
              value={item.name}
              onSave={(name) => rename(item, name)}
            />
            <span className="shrink-0 text-xs text-fg-subtle">
              {usage(item.applications_count)}
            </span>
            <Button
              size="icon-sm"
              variant="ghost"
              aria-label="Удалить"
              onClick={() => setDeleting(item)}
            >
              <Trash2 />
            </Button>
          </>
        )}
      />
      <form
        className="mt-3 flex gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          handleAdd();
        }}
      >
        <Input
          value={newName}
          onChange={(e) => setNewName(e.target.value)}
          placeholder="Новое название"
        />
        <Button
          type="submit"
          disabled={newName.trim() === "" || create.isPending}
        >
          <Plus />
          Добавить
        </Button>
      </form>
      <ConfirmDialog
        isOpen={deleting !== null}
        onOpenChange={(isOpen) => !isOpen && setDeleting(null)}
        title={`Удалить «${deleting?.name ?? ""}»?`}
        description={
          deleting && deleting.applications_count > 0
            ? `Используется в: ${usage(deleting.applications_count)}. ${deleteNote}`
            : "Нигде не используется."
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

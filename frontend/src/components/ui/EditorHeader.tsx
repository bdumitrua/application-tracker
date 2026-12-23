import { ArrowLeft, Check, LoaderCircle } from "lucide-react";
import { useNavigate } from "react-router";
import type { ReactNode } from "react";
import { SAVE_BUTTON_ID } from "@/hooks/useSaveShortcut";
import { Button } from "./Button";
import { UnsavedChangesDialog } from "./UnsavedChangesDialog";

export type SaveState = {
  isNew: boolean;
  isDirty: boolean;
  canSave: boolean;
  isSaving: boolean;
  onSave: () => void;
};

type Props = {
  title: string;
  subtitle: string | null;
  save: SaveState;
  /** a delete button for a saved record, a cancel link for a new one */
  actions: ReactNode;
};

/** Sticky header of an application or company page */
export function EditorHeader({ title, subtitle, save, actions }: Props) {
  const navigate = useNavigate();

  return (
    <header className="sticky top-0 z-30 border-b border-border bg-bg/85 backdrop-blur">
      <div className="mx-auto flex w-full max-w-7xl items-center gap-3 px-4 py-3 md:px-6">
        <Button
          size="icon"
          variant="ghost"
          aria-label="Назад"
          onClick={() => navigate(-1)}
        >
          <ArrowLeft />
        </Button>
        <div className="min-w-0 flex-1">
          <h1 className="truncate text-base font-semibold md:text-lg">
            {title}
          </h1>
          {subtitle ? (
            <p className="truncate text-xs text-fg-muted md:text-sm">
              {subtitle}
            </p>
          ) : null}
        </div>
        {save.isDirty ? (
          <span className="hidden text-xs text-fg-subtle sm:inline">
            Есть несохранённые изменения
          </span>
        ) : save.isNew ? null : (
          <span className="hidden items-center gap-1 text-xs text-fg-subtle sm:inline-flex">
            <Check className="size-3.5" /> Сохранено
          </span>
        )}
        {actions}
        <Button
          id={SAVE_BUTTON_ID}
          variant="primary"
          disabled={!save.canSave}
          onClick={save.onSave}
        >
          {save.isSaving ? <LoaderCircle className="animate-spin" /> : null}
          {save.isNew ? "Создать" : "Сохранить"}
        </Button>
      </div>
      <UnsavedChangesDialog isDirty={save.isDirty} />
    </header>
  );
}

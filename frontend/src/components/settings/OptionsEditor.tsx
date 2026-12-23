import { ArrowDown, ArrowUp, Plus, X } from "lucide-react";
import type { FieldDraft } from "@/hooks/useFieldDraft";
import { Button } from "../ui/Button";
import { Input } from "../ui/Input";

type Props = { draft: FieldDraft };

export function OptionsEditor({ draft }: Props) {
  return (
    <div className="flex flex-col gap-1.5">
      {draft.options.map((option, index) => (
        <div key={option.key} className="flex items-center gap-1">
          <Input
            value={option.label}
            onChange={(e) => draft.updateOption(option.key, e.target.value)}
            placeholder={`Вариант ${index + 1}`}
            autoFocus={option.id === undefined && option.label === ""}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                draft.addOption();
              }
            }}
          />
          {option.usage_count > 0 ? (
            <span
              className="shrink-0 px-1 text-xs text-fg-subtle"
              title="Сколько откликов используют вариант"
            >
              {option.usage_count}
            </span>
          ) : null}
          <Button
            size="icon-sm"
            variant="ghost"
            aria-label="Выше"
            disabled={index === 0}
            onClick={() => draft.moveOption(option.key, -1)}
          >
            <ArrowUp />
          </Button>
          <Button
            size="icon-sm"
            variant="ghost"
            aria-label="Ниже"
            disabled={index === draft.options.length - 1}
            onClick={() => draft.moveOption(option.key, 1)}
          >
            <ArrowDown />
          </Button>
          <Button
            size="icon-sm"
            variant="ghost"
            aria-label="Удалить вариант"
            onClick={() => draft.removeOption(option.key)}
          >
            <X />
          </Button>
        </div>
      ))}
      <Button
        size="sm"
        variant="ghost"
        className="self-start"
        onClick={draft.addOption}
      >
        <Plus />
        Вариант
      </Button>
    </div>
  );
}

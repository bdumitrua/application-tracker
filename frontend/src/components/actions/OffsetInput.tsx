import { parseNumber } from "@/lib/applicationDraft";
import { cn } from "@/lib/cn";
import {
  OFFSET_UNITS,
  splitOffset,
  UNIT_LABELS,
  UNIT_MINUTES,
} from "@/lib/reminders";
import { Input } from "../ui/Input";

type Props = {
  minutes: number;
  onChange: (minutes: number) => void;
};

/** "за [2] [мин|ч|дн] до" */
export function OffsetInput({ minutes, onChange }: Props) {
  const { amount, unit } = splitOffset(minutes);

  return (
    <div className="flex flex-wrap items-center gap-1.5 text-sm">
      <span className="text-fg-muted">за</span>
      <Input
        type="number"
        min={0}
        value={amount}
        onChange={(e) =>
          onChange(
            Math.max(0, parseNumber(e.target.value) ?? 0) * UNIT_MINUTES[unit],
          )
        }
        className="h-8 w-16"
        aria-label="Сколько"
      />
      <div className="flex overflow-hidden rounded-lg border border-border">
        {OFFSET_UNITS.map((option) => (
          <button
            key={option}
            type="button"
            aria-pressed={unit === option}
            onClick={() => onChange(amount * UNIT_MINUTES[option])}
            className={cn(
              "h-8 px-2.5 text-xs transition-colors",
              unit === option
                ? "bg-accent/15 text-fg"
                : "text-fg-muted hover:bg-surface-3",
            )}
          >
            {UNIT_LABELS[option]}
          </button>
        ))}
      </div>
      <span className="text-fg-muted">до</span>
    </div>
  );
}

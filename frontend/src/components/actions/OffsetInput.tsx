import { useState } from "react";
import { cn } from "@/lib/cn";
import {
  OFFSET_UNITS,
  offsetAmount,
  offsetMinutes,
  offsetUnit,
  splitOffset,
  UNIT_LABELS,
  type OffsetUnit,
} from "@/lib/reminders";
import { NumberInput } from "../ui/NumberInput";

type Props = {
  minutes: number;
  onChange: (minutes: number) => void;
};

/** "за [2] [мин|ч|дн] до" */
export function OffsetInput({ minutes, onChange }: Props) {
  const [picked, setPicked] = useState({
    minutes,
    unit: splitOffset(minutes).unit,
  });
  const unit = offsetUnit(picked, minutes);
  const amount = offsetAmount(minutes, unit);

  const handleChange = (nextAmount: number, nextUnit: OffsetUnit) => {
    const next = offsetMinutes(nextAmount, nextUnit);
    setPicked({ minutes: next, unit: nextUnit });
    onChange(next);
  };

  return (
    <div className="flex flex-wrap items-center gap-1.5 text-sm">
      <span className="text-fg-muted">за</span>
      <NumberInput
        min={0}
        value={amount}
        onChange={(value) => value !== null && handleChange(value, unit)}
        className="h-8 w-16"
        aria-label="Сколько"
      />
      <div className="flex overflow-hidden rounded-lg border border-border">
        {OFFSET_UNITS.map((option) => (
          <button
            key={option}
            type="button"
            aria-pressed={unit === option}
            onClick={() => handleChange(amount, option)}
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

import { Plus } from "lucide-react";
import { Link } from "react-router";
import type { ActionFilters } from "@/lib/actionBoard";
import { ACTION_TYPE_LABELS } from "@/lib/labels";
import { ACTION_TYPES } from "@/lib/types";
import { buttonVariants } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { OptionPicker } from "../ui/OptionPicker";

type Props = {
  filters: ActionFilters;
  onFiltersChange: (filters: ActionFilters) => void;
  companies: { id: number; name: string }[];
};

export function ActionsToolbar({ filters, onFiltersChange, companies }: Props) {
  const toggleType = (type: string) =>
    onFiltersChange({
      ...filters,
      types: filters.types.includes(type)
        ? filters.types.filter((t) => t !== type)
        : [...filters.types, type],
    });

  return (
    <header className="flex flex-wrap items-center gap-2 border-b border-border px-4 py-3 md:px-6">
      <h1 className="mr-2 text-base font-semibold md:text-lg">Задачи</h1>
      <div className="flex flex-wrap gap-1.5">
        {ACTION_TYPES.map((type) => (
          <Chip
            key={type}
            isActive={filters.types.includes(type)}
            onClick={() => toggleType(type)}
            className="h-7 px-2.5 text-xs"
          >
            {ACTION_TYPE_LABELS[type]}
          </Chip>
        ))}
      </div>
      <div className="w-full sm:w-56">
        <OptionPicker
          options={companies.map((c) => ({ id: c.id, label: c.name }))}
          value={filters.companyIds}
          onChange={(companyIds) => onFiltersChange({ ...filters, companyIds })}
          isMultiple
          placeholder="Все компании"
        />
      </div>
      <Link
        to="/actions/new"
        className={buttonVariants({ variant: "primary", className: "ml-auto" })}
      >
        <Plus />
        Новая задача
      </Link>
    </header>
  );
}

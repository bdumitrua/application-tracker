import { Building2, Plus, Search } from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/cn";
import { matchCompanies } from "@/lib/companyDraft";
import { fieldClass } from "../ui/Input";

type Props = {
  companies: { id: number; name: string }[];
  onPick: (id: number) => void;
  onCreate: (name: string) => void;
};

/** Step 1 of a new application: find a company by name or start a new one */
export function CompanyFinder({ companies, onPick, onCreate }: Props) {
  const [text, setText] = useState("");
  const { matches, exactId } = matchCompanies(companies, text);
  const name = text.trim();

  return (
    <div className="flex flex-col gap-3">
      <div className="relative">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-fg-subtle" />
        <input
          autoFocus
          value={text}
          onChange={(event) => setText(event.target.value)}
          onKeyDown={(event) => {
            if (event.key !== "Enter") return;
            if (exactId !== null) onPick(exactId);
            // a partial match is ambiguous: the user clicks the one they mean
            else if (name && matches.length === 0) onCreate(name);
          }}
          placeholder="Название компании"
          className={cn(fieldClass, "h-11 pl-9 text-base")}
        />
      </div>
      <ul className="flex flex-col gap-1">
        {matches.map((company) => (
          <li key={company.id}>
            <button
              type="button"
              onClick={() => onPick(company.id)}
              className="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm hover:bg-surface-2"
            >
              <Building2 className="size-4 text-fg-subtle" />
              {company.name}
            </button>
          </li>
        ))}
        {name && exactId === null ? (
          <li>
            <button
              type="button"
              onClick={() => onCreate(name)}
              className="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm text-accent hover:bg-surface-2"
            >
              <Plus className="size-4" />
              Создать «{name}»
            </button>
          </li>
        ) : null}
        {!name && companies.length === 0 ? (
          <li className="px-3 py-2 text-sm text-fg-subtle">
            Компаний ещё нет — введите название новой.
          </li>
        ) : null}
      </ul>
    </div>
  );
}

import { pickSnippets } from "@/lib/highlight";
import type { CompanyListItem } from "@/lib/types";
import { HighlightText } from "../board/HighlightText";

type Props = { company: CompanyListItem };

/** The name in the companies table, with a search match under it */
export function CompanyNameCell({ company }: Props) {
  const name = company.highlight?.name?.[0];
  const snippet = pickSnippets(company.highlight, 1, ["name"])[0];
  return (
    <div className="flex min-w-0 flex-col">
      <span className="truncate">
        {name ? <HighlightText fragment={name} /> : company.name}
      </span>
      {snippet ? (
        <span className="truncate text-xs font-normal text-fg-muted">
          <span className="text-fg-subtle">{snippet.label}: </span>
          <HighlightText fragment={snippet.fragment} />
        </span>
      ) : null}
    </div>
  );
}

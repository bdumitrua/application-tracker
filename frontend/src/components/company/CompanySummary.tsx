import { ArrowUpRight, Globe, MapPin } from "lucide-react";
import { Link } from "react-router";
import { companyPlace } from "@/lib/companyDraft";
import { safeHref, shortUrl } from "@/lib/format";
import type { Company } from "@/lib/types";

type Props = { company: Company };

/** Basics of a company; the name opens the full record */
export function CompanySummary({ company }: Props) {
  const place = companyPlace(company);
  const website = safeHref(company.website);

  return (
    <div className="flex flex-col gap-2">
      <Link
        to={`/companies/${company.id}`}
        className="group inline-flex items-center gap-1 self-start text-base font-semibold hover:text-accent"
      >
        {company.name}
        <ArrowUpRight className="size-4 text-fg-subtle group-hover:text-accent" />
      </Link>
      {place || website ? (
        <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-fg-muted">
          {place ? (
            <span className="inline-flex items-center gap-1.5">
              <MapPin className="size-3.5 text-fg-subtle" />
              {place}
            </span>
          ) : null}
          {website ? (
            <a
              href={website}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 hover:text-accent"
            >
              <Globe className="size-3.5 text-fg-subtle" />
              {shortUrl(website)}
            </a>
          ) : null}
        </div>
      ) : null}
      {company.about ? (
        <p className="line-clamp-3 text-sm whitespace-pre-line text-fg-muted">
          {company.about}
        </p>
      ) : null}
    </div>
  );
}

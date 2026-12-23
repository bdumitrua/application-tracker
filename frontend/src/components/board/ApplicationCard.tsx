import { Calendar, MapPin, MessageSquare, Wallet } from "lucide-react";
import { cn } from "@/lib/cn";
import { companyPlace } from "@/lib/companyDraft";
import { formatDate, formatSalary } from "@/lib/format";
import { pickSnippets } from "@/lib/highlight";
import { WORK_FORMAT_LABELS } from "@/lib/labels";
import type { ApplicationListItem, Status } from "@/lib/types";
import { NextActionBadge } from "../actions/NextActionBadge";
import { CardMenu } from "./CardMenu";
import { HighlightText } from "./HighlightText";

type Props = {
  application: ApplicationListItem;
  sourceName: string | null;
  statuses: Status[];
  onMove: (statusId: number) => void;
  isOverlay?: boolean;
  isPlaceholder?: boolean;
};

export function ApplicationCard({
  application,
  sourceName,
  statuses,
  onMove,
  isOverlay = false,
  isPlaceholder = false,
}: Props) {
  const salary = formatSalary(application);
  const place = companyPlace(application.company);
  const applied = formatDate(application.applied_at);
  const company = application.highlight?.company?.[0];
  const title = application.highlight?.job_title?.[0];
  const snippets = pickSnippets(application.highlight, 2);

  return (
    <div
      className={cn(
        "group relative flex flex-col gap-2 rounded-xl border border-border bg-surface-2 p-3 text-left transition-[border-color,box-shadow]",
        "hover:border-border-strong",
        isOverlay &&
          "rotate-2 cursor-grabbing border-accent/50 shadow-2xl shadow-overlay",
        isPlaceholder && "opacity-40",
      )}
    >
      <div className="flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">
            {company ? (
              <HighlightText fragment={company} />
            ) : (
              application.company.name
            )}
          </p>
          <p className="mt-0.5 line-clamp-2 text-[13px] leading-snug text-fg-muted">
            {title ? <HighlightText fragment={title} /> : application.job_title}
          </p>
        </div>
        {isOverlay ? null : (
          <CardMenu
            currentStatusId={application.status_id}
            statuses={statuses}
            onMove={onMove}
          />
        )}
      </div>

      {salary || application.work_format || place ? (
        <div className="flex flex-wrap gap-1.5 text-xs">
          {salary ? (
            <span className="inline-flex items-center gap-1 rounded-md bg-success/10 px-1.5 py-0.5 text-success">
              <Wallet className="size-3" />
              {salary}
            </span>
          ) : null}
          {application.work_format ? (
            <span className="rounded-md bg-surface-3 px-1.5 py-0.5 text-fg-muted">
              {WORK_FORMAT_LABELS[application.work_format]}
            </span>
          ) : null}
          {place ? (
            <span className="inline-flex max-w-full items-center gap-1 truncate rounded-md bg-surface-3 px-1.5 py-0.5 text-fg-muted">
              <MapPin className="size-3 shrink-0" />
              <span className="truncate">{place}</span>
            </span>
          ) : null}
        </div>
      ) : null}

      {snippets.map((snippet) => (
        <p
          key={`${snippet.label}-${snippet.fragment}`}
          className="line-clamp-2 rounded-md bg-surface-3/60 px-2 py-1 text-xs text-fg-muted"
        >
          <span className="text-fg-subtle">{snippet.label}: </span>
          <HighlightText fragment={snippet.fragment} />
        </p>
      ))}

      <div className="flex items-center gap-3 text-xs text-fg-subtle">
        {application.next_action ? (
          <NextActionBadge nextAction={application.next_action} />
        ) : null}
        {sourceName ? <span className="truncate">{sourceName}</span> : null}
        {applied ? (
          <span className="inline-flex shrink-0 items-center gap-1">
            <Calendar className="size-3" />
            {applied}
          </span>
        ) : null}
        {application.comments_count > 0 ? (
          <span className="ml-auto inline-flex shrink-0 items-center gap-1">
            <MessageSquare className="size-3" />
            {application.comments_count}
          </span>
        ) : null}
      </div>
    </div>
  );
}

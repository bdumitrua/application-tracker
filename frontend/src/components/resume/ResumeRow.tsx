import { Link } from "react-router";
import { pluralize } from "@/lib/format";
import { versionLabel } from "@/lib/resumeHistory";
import type { Resume } from "@/lib/types";

type Props = { resume: Resume };

/** Name linking to the card, the current version and how many applications use it */
export function ResumeRow({ resume }: Props) {
  const count = resume.applications_count;
  return (
    <>
      <Link
        to={`/resumes/${resume.id}`}
        className="min-w-0 flex-1 truncate text-sm font-medium hover:text-accent hover:underline"
      >
        {resume.name}
      </Link>
      <span className="shrink-0 text-xs text-fg-subtle">
        {versionLabel(
          resume.current_version.number,
          resume.current_version.created_at,
        )}
      </span>
      <span className="w-24 shrink-0 text-right text-xs text-fg-subtle">
        {count} {pluralize(count, "отклик", "отклика", "откликов")}
      </span>
    </>
  );
}

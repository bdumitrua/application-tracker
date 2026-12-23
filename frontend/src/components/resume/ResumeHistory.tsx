import { ChevronDown } from "lucide-react";
import { Link } from "react-router";
import { useState } from "react";
import { cn } from "@/lib/cn";
import { formatDateTime } from "@/lib/format";
import { versionChanges } from "@/lib/resumeHistory";
import type { ResumeVersion } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { TextDiff } from "./TextDiff";

type Props = { resumeId: number; versions: ResumeVersion[] };

/** Versions newest first with what each changed; a text change unfolds into a diff */
export function ResumeHistory({ resumeId, versions }: Props) {
  const [openId, setOpenId] = useState<number | null>(null);

  return (
    <FormSection title="История">
      <ol className="flex flex-col gap-2">
        {versions.map((version, index) => {
          const previous = versions[index + 1];
          const changes = versionChanges(previous, version);
          const isTextChanged =
            previous !== undefined && previous.text !== version.text;
          const isOpen = openId === version.id;
          return (
            <li
              key={version.id}
              className="rounded-lg border border-border px-3 py-2 text-sm"
            >
              <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                <Link
                  to={`/resumes/${resumeId}?version=${version.number}`}
                  className="font-medium hover:text-accent hover:underline"
                >
                  v{version.number}
                </Link>
                <span className="text-xs text-fg-subtle">
                  {formatDateTime(version.created_at)}
                </span>
                <span className="text-xs text-fg-muted">
                  {changes.join(", ")}
                </span>
                {isTextChanged ? (
                  <button
                    type="button"
                    className="ml-auto inline-flex items-center gap-1 text-xs text-accent hover:underline"
                    onClick={() => setOpenId(isOpen ? null : version.id)}
                  >
                    Изменения текста
                    <ChevronDown
                      className={cn(
                        "size-3.5 transition-transform",
                        isOpen && "rotate-180",
                      )}
                    />
                  </button>
                ) : null}
              </div>
              {version.note ? (
                <p className="mt-1 text-fg-muted">{version.note}</p>
              ) : null}
              {isOpen && previous ? (
                <div className="mt-2">
                  <TextDiff before={previous.text} after={version.text} />
                </div>
              ) : null}
            </li>
          );
        })}
      </ol>
    </FormSection>
  );
}

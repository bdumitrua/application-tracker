import { Link } from "react-router";
import { formatDateTime, safeHref } from "@/lib/format";
import type { ResumeVersion } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Field } from "../ui/Field";
import { TaskFileList } from "../actions/TaskFileList";

type Props = {
  resumeId: number;
  version: ResumeVersion;
  currentNumber: number;
};

/** An old version, read-only, with a way back to the current one */
export function ResumeVersionView({ resumeId, version, currentNumber }: Props) {
  const href = safeHref(version.url);
  return (
    <div className="flex flex-col gap-4">
      <div className="rounded-lg border border-accent/40 bg-accent/10 px-4 py-3 text-sm">
        Это версия {version.number} от {formatDateTime(version.created_at)},
        текущая — v{currentNumber}.{" "}
        <Link
          to={`/resumes/${resumeId}`}
          className="text-accent hover:underline"
        >
          Открыть текущую
        </Link>
      </div>
      <FormSection title={`v${version.number} · ${version.name}`}>
        <div className="flex flex-col gap-4 text-sm">
          {version.note ? (
            <p className="text-fg-muted">{version.note}</p>
          ) : null}
          {version.url ? (
            <Field label="Ссылка">
              {href ? (
                <a
                  href={href}
                  target="_blank"
                  rel="noreferrer"
                  className="break-all text-accent hover:underline"
                >
                  {version.url}
                </a>
              ) : (
                <span className="break-all">{version.url}</span>
              )}
            </Field>
          ) : null}
          {version.text ? (
            <Field label="Текст">
              <p className="whitespace-pre-wrap">{version.text}</p>
            </Field>
          ) : null}
          {version.files.length > 0 ? (
            <Field label="Файлы">
              <TaskFileList
                rows={version.files.map((file) => ({
                  key: String(file.id),
                  name: file.name,
                  size: file.size,
                  href: `/api/resume-files/${file.id}`,
                }))}
                isBusy={false}
              />
            </Field>
          ) : null}
          {!version.url && !version.text && version.files.length === 0 ? (
            <p className="text-fg-subtle">В этой версии только название.</p>
          ) : null}
        </div>
      </FormSection>
    </div>
  );
}

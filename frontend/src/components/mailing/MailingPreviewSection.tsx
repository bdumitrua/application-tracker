import { FileText } from "lucide-react";
import { useDebouncedValue } from "@/hooks/useDebouncedValue";
import { ApiError, errorMessage } from "@/lib/api";
import { cn } from "@/lib/cn";
import {
  CAPTION_LIMIT,
  contentProblem,
  lengthProblem,
  TEXT_LIMIT,
  type MailingDraft,
} from "@/lib/mailingDraft";
import { useMailingPreview } from "@/lib/mailingQueries";
import { entityTree } from "@/lib/mailingText";
import { FormSection } from "../application/FormSection";
import { EntityView } from "./EntityView";

type Props = { draft: MailingDraft };

const PREVIEW_DELAY_MS = 400;

/** MAIL-5: the parser's message about the text, or the request's own error */
function previewError(error: unknown): string {
  if (error instanceof ApiError && error.fieldErrors.text?.[0]) {
    return error.fieldErrors.text[0];
  }
  return errorMessage(error);
}

/** The post as Telegram shows it, its visible length and what blocks a send */
export function MailingPreviewSection({ draft }: Props) {
  const text = useDebouncedValue(draft.text, PREVIEW_DELAY_MS);
  const preview = useMailingPreview(draft.format, text);
  const hasText = draft.send_mode !== "files" && text.trim() !== "";
  const length = hasText ? (preview.data?.visible_length ?? 0) : 0;
  const limit = draft.send_mode === "caption" ? CAPTION_LIMIT : TEXT_LIMIT;
  const problem =
    contentProblem(
      draft.send_mode,
      draft.text.trim() !== "",
      draft.files.length,
    ) ?? lengthProblem(draft.send_mode, length);
  const files = draft.send_mode === "text" ? [] : draft.files;
  const filesFirst = draft.send_mode === "caption";

  const fileBlock =
    files.length > 0 ? (
      <ul className="flex flex-col gap-1">
        {files.map((file) => (
          <li key={file.id} className="flex items-center gap-2 text-sm">
            <FileText className="size-4 shrink-0 text-fg-subtle" />
            <span className="min-w-0 truncate">{file.name}</span>
          </li>
        ))}
      </ul>
    ) : null;

  return (
    <FormSection
      title="Превью"
      className="min-w-0"
      action={
        hasText ? (
          <span
            className={cn(
              "text-xs tabular-nums",
              length > limit ? "text-danger" : "text-fg-subtle",
            )}
          >
            {length} из {limit}
          </span>
        ) : null
      }
    >
      <div className="flex flex-col gap-3 rounded-xl bg-surface-2 p-3">
        {filesFirst ? fileBlock : null}
        {hasText && preview.error ? (
          <p className="text-sm text-danger">{previewError(preview.error)}</p>
        ) : hasText && preview.data ? (
          <div className="text-sm leading-relaxed wrap-anywhere whitespace-pre-wrap">
            <EntityView
              nodes={entityTree(preview.data.text, preview.data.entities)}
            />
          </div>
        ) : draft.send_mode === "files" ? null : (
          <p className="text-sm text-fg-subtle">Текста пока нет.</p>
        )}
        {filesFirst ? null : fileBlock}
      </div>
      {problem ? <p className="mt-2 text-xs text-danger">{problem}</p> : null}
    </FormSection>
  );
}

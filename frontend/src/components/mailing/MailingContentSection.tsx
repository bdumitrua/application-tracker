import { Paperclip, Plus } from "lucide-react";
import { useRef } from "react";
import type { MailingForm } from "@/hooks/useMailingForm";
import { MAILING_FORMAT_LABELS, MAILING_SEND_MODE_LABELS } from "@/lib/labels";
import { MAX_MAILING_FILES } from "@/lib/mailingDraft";
import { MAILING_FORMATS, MAILING_SEND_MODES } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { MailingFileList } from "./MailingFileList";
import { MailingTextEditor } from "./MailingTextEditor";

type Props = { form: MailingForm };

/** Name, send mode, the text with its format, and the files (MAIL-3, MAIL-6) */
export function MailingContentSection({ form }: Props) {
  const { draft, errors, set } = form;
  const fileInput = useRef<HTMLInputElement>(null);
  const hasText = draft.send_mode !== "files";
  const hasFiles = draft.send_mode !== "text";

  const handleFiles = (list: FileList | null) => {
    form.addFiles(Array.from(list ?? []));
    if (fileInput.current) fileInput.current.value = "";
  };

  return (
    <FormSection title="Что отправлять" className="min-w-0">
      <div className="flex flex-col gap-4">
        <Field label="Название" error={errors.name}>
          <Input
            value={draft.name}
            onChange={(e) => set("name", e.target.value)}
            placeholder="Например: Backend-резюме в PHP-каналы"
            maxLength={255}
          />
        </Field>
        <Field label="Как отправлять" error={errors.send_mode}>
          <div className="flex flex-wrap gap-1.5">
            {MAILING_SEND_MODES.map((mode) => (
              <Chip
                key={mode}
                isActive={draft.send_mode === mode}
                onClick={() => set("send_mode", mode)}
              >
                {MAILING_SEND_MODE_LABELS[mode]}
              </Chip>
            ))}
          </div>
        </Field>
        {hasText ? (
          <>
            <Field label="Формат текста" error={errors.format}>
              <div className="flex flex-wrap gap-1.5">
                {MAILING_FORMATS.map((format) => (
                  <Chip
                    key={format}
                    isActive={draft.format === format}
                    onClick={() => set("format", format)}
                  >
                    {MAILING_FORMAT_LABELS[format]}
                  </Chip>
                ))}
              </div>
            </Field>
            <MailingTextEditor
              format={draft.format}
              text={draft.text}
              error={errors.text}
              onChange={(text) => set("text", text)}
            />
          </>
        ) : null}
        {hasFiles ? (
          <Field
            label="Файлы"
            error={errors.file_ids ?? errors["file_ids.0"]}
            hint={`До ${MAX_MAILING_FILES} файлов по 20 МБ; несколько уйдут одним альбомом в этом порядке`}
          >
            {draft.files.length > 0 ? (
              <MailingFileList
                files={draft.files}
                isBusy={form.isUploading}
                onMove={form.moveFile}
                onRemove={form.removeFile}
              />
            ) : null}
            {draft.files.length < MAX_MAILING_FILES ? (
              <div>
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={form.isUploading}
                  onClick={() => fileInput.current?.click()}
                >
                  <Plus />
                  <Paperclip /> Файл
                </Button>
                <input
                  ref={fileInput}
                  type="file"
                  multiple
                  hidden
                  onChange={(e) => handleFiles(e.target.files)}
                />
              </div>
            ) : null}
          </Field>
        ) : null}
      </div>
    </FormSection>
  );
}

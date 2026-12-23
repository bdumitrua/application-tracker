import { Link2, Paperclip, Plus, TextQuote } from "lucide-react";
import { useRef, useState } from "react";
import type { ResumeForm } from "@/hooks/useResumeForm";
import { MAX_ACTION_FILES } from "@/lib/actionFiles";
import { FieldRemoveButton } from "../actions/FieldRemoveButton";
import { LinkAction } from "../actions/LinkAction";
import { TaskFileList } from "../actions/TaskFileList";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Textarea } from "../ui/Textarea";

type Props = { form: ResumeForm };

/** Name, then a link, a text and files shown only when filled or added */
export function ResumeContentFields({ form }: Props) {
  const { draft, errors, set } = form;
  const fileInput = useRef<HTMLInputElement>(null);
  const [isLinkOpen, setIsLinkOpen] = useState(false);
  const [isTextOpen, setIsTextOpen] = useState(false);
  const hasLink = isLinkOpen || draft.url !== "";
  const hasText = isTextOpen || draft.text !== "";
  const fileRows = draft.files.map((file) => ({
    key: String(file.id),
    name: file.name,
    size: file.size,
    href: `/api/resume-files/${file.id}`,
  }));

  const handleFiles = (list: FileList | null) => {
    form.addFiles(Array.from(list ?? []));
    if (fileInput.current) fileInput.current.value = "";
  };

  return (
    <div className="flex flex-col gap-4">
      <Field label="Название" error={errors.name}>
        <Input
          value={draft.name}
          onChange={(e) => set("name", e.target.value)}
        />
      </Field>
      {hasLink ? (
        <Field
          label="Ссылка"
          error={errors.url}
          action={
            <span className="flex items-center gap-3">
              <LinkAction value={draft.url} />
              <FieldRemoveButton
                onClick={() => {
                  set("url", "");
                  setIsLinkOpen(false);
                }}
              />
            </span>
          }
        >
          <Input
            type="url"
            value={draft.url}
            onChange={(e) => set("url", e.target.value)}
            placeholder="https://"
            autoFocus={isLinkOpen && draft.url === ""}
          />
        </Field>
      ) : null}
      {hasText ? (
        <Field
          label="Текст"
          error={errors.text}
          action={
            <FieldRemoveButton
              onClick={() => {
                set("text", "");
                setIsTextOpen(false);
              }}
            />
          }
        >
          <Textarea
            value={draft.text}
            onChange={(e) => set("text", e.target.value)}
            placeholder="Вставьте текст резюме"
            className="max-h-[70vh] min-h-48"
            autoFocus={isTextOpen && draft.text === ""}
          />
        </Field>
      ) : null}
      {fileRows.length > 0 ? (
        <Field label="Файлы" error={errors.file_ids ?? errors["file_ids.0"]}>
          <TaskFileList
            rows={fileRows}
            isBusy={form.isUploading}
            onRemove={(key) => form.removeFile(Number(key))}
          />
        </Field>
      ) : null}
      <div className="flex flex-wrap gap-1.5">
        {hasLink ? null : (
          <Button variant="ghost" size="sm" onClick={() => setIsLinkOpen(true)}>
            <Plus />
            <Link2 /> Ссылка
          </Button>
        )}
        {hasText ? null : (
          <Button variant="ghost" size="sm" onClick={() => setIsTextOpen(true)}>
            <Plus />
            <TextQuote /> Текст
          </Button>
        )}
        {draft.files.length < MAX_ACTION_FILES ? (
          <Button
            variant="ghost"
            size="sm"
            disabled={form.isUploading}
            onClick={() => fileInput.current?.click()}
          >
            <Plus />
            <Paperclip /> Файл
          </Button>
        ) : null}
        <input
          ref={fileInput}
          type="file"
          multiple
          hidden
          onChange={(e) => handleFiles(e.target.files)}
        />
      </div>
      <Field
        label="Что изменилось"
        error={errors.note}
        hint="Попадёт в историю рядом с версией"
      >
        <Input
          value={draft.note}
          onChange={(e) => set("note", e.target.value)}
          placeholder="Например: обновил опыт в последней компании"
          maxLength={255}
        />
      </Field>
    </div>
  );
}

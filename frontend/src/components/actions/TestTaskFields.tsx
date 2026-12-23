import { Link2, Paperclip, Plus, TextQuote } from "lucide-react";
import { useRef, useState } from "react";
import type { ActionForm } from "@/hooks/useActionForm";
import type { TaskFiles } from "@/hooks/useTaskFiles";
import { MAX_ACTION_FILES } from "@/lib/actionFiles";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Textarea } from "../ui/Textarea";
import { FieldRemoveButton } from "./FieldRemoveButton";
import { LinkAction } from "./LinkAction";
import { TaskFileList } from "./TaskFileList";

type Props = { form: ActionForm; files: TaskFiles };

/** The task itself — a link, a text, files — shows only what is filled or added */
export function TestTaskFields({ form, files }: Props) {
  const { draft, errors, setDetail } = form;
  const details = draft.details;
  const fileInput = useRef<HTMLInputElement>(null);
  const [isLinkOpen, setIsLinkOpen] = useState(false);
  const [isTextOpen, setIsTextOpen] = useState(false);
  const hasLink = isLinkOpen || Boolean(details.task_url);
  const hasText = isTextOpen || Boolean(details.task_text);
  const canAddFile = files.rows.length < MAX_ACTION_FILES;

  const handleFiles = (list: FileList | null) => {
    files.add(Array.from(list ?? []));
    if (fileInput.current) fileInput.current.value = "";
  };

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label="Выдано" error={errors["details.issued_on"]}>
        <Input
          type="date"
          value={details.issued_on ?? ""}
          onChange={(e) => setDetail("issued_on", e.target.value)}
        />
      </Field>
      <Field
        label="Куда отправить решение"
        error={errors["details.submit_to"]}
        action={<LinkAction value={details.submit_to} />}
      >
        <Input
          value={details.submit_to ?? ""}
          onChange={(e) => setDetail("submit_to", e.target.value)}
          placeholder="Ссылка, почта или «ответить на письмо»"
        />
      </Field>
      {hasLink ? (
        <Field
          label="Ссылка на задание"
          error={errors["details.task_url"]}
          className="sm:col-span-2"
          action={
            <span className="flex items-center gap-3">
              <LinkAction value={details.task_url} />
              <FieldRemoveButton
                onClick={() => {
                  setDetail("task_url", null);
                  setIsLinkOpen(false);
                }}
              />
            </span>
          }
        >
          <Input
            type="url"
            value={details.task_url ?? ""}
            onChange={(e) => setDetail("task_url", e.target.value)}
            placeholder="https://"
            autoFocus={isLinkOpen && !details.task_url}
          />
        </Field>
      ) : null}
      {hasText ? (
        <Field
          label="Текст задания"
          error={errors["details.task_text"]}
          className="sm:col-span-2"
          action={
            <FieldRemoveButton
              onClick={() => {
                setDetail("task_text", null);
                setIsTextOpen(false);
              }}
            />
          }
        >
          <Textarea
            value={details.task_text ?? ""}
            onChange={(e) => setDetail("task_text", e.target.value)}
            placeholder="Вставьте текст задания"
            className="max-h-[60vh] min-h-32"
            autoFocus={isTextOpen && !details.task_text}
          />
        </Field>
      ) : null}
      {files.rows.length > 0 ? (
        <Field label="Файлы" className="sm:col-span-2">
          <TaskFileList
            rows={files.rows}
            isBusy={files.isBusy}
            onRemove={files.remove}
          />
        </Field>
      ) : null}
      <div className="flex flex-wrap gap-1.5 sm:col-span-2">
        {hasLink ? null : (
          <Button variant="ghost" size="sm" onClick={() => setIsLinkOpen(true)}>
            <Plus />
            <Link2 /> Ссылка
          </Button>
        )}
        {hasText ? null : (
          <Button variant="ghost" size="sm" onClick={() => setIsTextOpen(true)}>
            <Plus />
            <TextQuote /> Текст задания
          </Button>
        )}
        {canAddFile ? (
          <Button
            variant="ghost"
            size="sm"
            disabled={files.isBusy}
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
    </div>
  );
}

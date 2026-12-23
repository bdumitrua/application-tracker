import { useNavigate } from "react-router";
import { useMailingForm } from "@/hooks/useMailingForm";
import { useSaveShortcut } from "@/hooks/useSaveShortcut";
import { formatDateTime } from "@/lib/format";
import { MAILING_STATUS_LABELS } from "@/lib/labels";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { toast } from "@/lib/toast";
import type { Mailing } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { CancelLink } from "../ui/CancelLink";
import { EditorHeader } from "../ui/EditorHeader";
import { MailingActions } from "./MailingActions";
import { MailingChatsSection } from "./MailingChatsSection";
import { MailingContentSection } from "./MailingContentSection";
import { MailingLog } from "./MailingLog";
import { MailingPreviewSection } from "./MailingPreviewSection";
import { ScheduleFields } from "./ScheduleFields";
import { TelegramAccountNotice } from "./TelegramAccountNotice";

type Props = { mailing: Mailing | null };

function subtitleOf(mailing: Mailing | null): string | null {
  if (!mailing) return null;
  const status = MAILING_STATUS_LABELS[mailing.status];
  return mailing.next_send_at
    ? `${status} · следующая отправка ${formatDateTime(mailing.next_send_at)}`
    : status;
}

/** The card: content and preview, chats and schedule, the log below */
export function MailingEditor({ mailing }: Props) {
  const navigate = useNavigate();
  const form = useMailingForm(mailing);
  const isArchived = mailing?.status === "archived";
  const canSave =
    form.isDirty && !form.isSaving && !form.isUploading && !isArchived;
  useSaveShortcut();
  const scheduleError = Object.entries(form.errors).find(([key]) =>
    key.startsWith("schedule"),
  )?.[1];

  const handleSave = () =>
    canSave &&
    form.save((saved) => {
      toast.success(mailing ? "Сохранено" : "Рассылка создана");
      if (!mailing)
        navigate(`/mailings/${saved.id}`, { replace: true, ...AFTER_SAVE });
    });

  return (
    <div className="flex flex-col">
      <EditorHeader
        title={form.draft.name || mailing?.name || "Новая рассылка"}
        subtitle={subtitleOf(mailing)}
        save={{
          isNew: mailing === null,
          isDirty: form.isDirty,
          canSave,
          isSaving: form.isSaving,
          onSave: handleSave,
        }}
        actions={
          mailing ? (
            <MailingActions mailing={mailing} isDirty={form.isDirty} />
          ) : (
            <CancelLink href="/mailings" />
          )
        }
      />
      <div className="mx-auto flex w-full max-w-7xl flex-col gap-4 px-4 py-5 md:px-6">
        <TelegramAccountNotice />
        {isArchived ? (
          <p className="text-sm text-fg-muted">
            Рассылка в архиве: чтобы изменить её, верните из архива.
          </p>
        ) : null}
        <fieldset
          // the card of a created mailing opens anew: edits made meanwhile would be lost
          disabled={isArchived || (mailing === null && form.isSaving)}
          className="grid min-w-0 items-start gap-4 lg:grid-cols-[3fr_2fr]"
        >
          <MailingContentSection form={form} />
          <MailingPreviewSection draft={form.draft} />
          <MailingChatsSection form={form} mailing={mailing} />
          <FormSection title="Расписание">
            <ScheduleFields
              schedule={form.draft.schedule}
              onChange={(schedule) => form.set("schedule", schedule)}
              error={scheduleError}
            />
          </FormSection>
        </fieldset>
        {mailing ? <MailingLog mailingId={mailing.id} /> : null}
      </div>
    </div>
  );
}

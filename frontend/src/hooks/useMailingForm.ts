import { useState } from "react";
import { fileRejection } from "@/lib/actionFiles";
import { ApiError, errorMessage } from "@/lib/api";
import { todayIso } from "@/lib/format";
import {
  draftFromMailing,
  emptyDraft,
  inputFromDraft,
  omitUnchangedPause,
  MAX_MAILING_FILES,
  type MailingDraft,
} from "@/lib/mailingDraft";
import { mergeMailing } from "@/lib/mailingMerge";
import { useSaveMailing, useUploadMailingFile } from "@/lib/mailingQueries";
import { toast } from "@/lib/toast";
import type { Mailing, MailingChatInput } from "@/lib/types";
import { uploadAll } from "@/lib/uploads";

/** The API keys errors like "chats.0.own_schedule.date": keep the first message of each */
function firstMessages(error: unknown): Record<string, string> {
  if (!(error instanceof ApiError)) return {};
  const result: Record<string, string> = {};
  for (const [key, messages] of Object.entries(error.fieldErrors)) {
    if (messages[0]) result[key] = messages[0];
  }
  return result;
}

/**
 * The card's form; `mailing` is null for a new one. When the server has a newer
 * mailing, the fields not touched here follow it and the edits stay. Picked
 * files upload at once and join the mailing on save.
 */
export function useMailingForm(mailing: Mailing | null) {
  const [draft, setDraft] = useState<MailingDraft>(() =>
    mailing ? draftFromMailing(mailing) : emptyDraft(todayIso()),
  );
  /** what the draft is compared with: the mailing as the server has it */
  const [base, setBase] = useState(draft);
  const [seen, setSeen] = useState(mailing);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [uploadingBatches, setUploadingBatches] = useState(0);
  const upload = useUploadMailingFile();
  const saveMailing = useSaveMailing(mailing?.id ?? null);
  const input = inputFromDraft(draft);

  // the answer of a running save is merged by the save itself
  if (mailing && mailing !== seen && !saveMailing.isPending) {
    const stored = draftFromMailing(mailing);
    setSeen(mailing);
    setDraft(mergeMailing(draft, base, stored));
    setBase(stored);
  }

  const set = <K extends keyof MailingDraft>(key: K, value: MailingDraft[K]) =>
    setDraft((previous) => ({ ...previous, [key]: value }));

  const addChat = (chat: MailingChatInput) =>
    setDraft((previous) => ({ ...previous, chats: [...previous.chats, chat] }));

  const updateChat = (index: number, patch: Partial<MailingChatInput>) =>
    setDraft((previous) => ({
      ...previous,
      chats: previous.chats.map((chat, i) =>
        i === index ? { ...chat, ...patch } : chat,
      ),
    }));

  const removeChat = (index: number) =>
    setDraft((previous) => ({
      ...previous,
      chats: previous.chats.filter((_, i) => i !== index),
    }));

  const uploadBatch = async (files: File[]) => {
    // the mutation's own isPending says nothing about files that wait for their turn
    setUploadingBatches((count) => count + 1);
    const { uploaded, failed } = await uploadAll(files, (file) =>
      upload.mutateAsync(file),
    );
    setUploadingBatches((count) => count - 1);
    if (uploaded.length > 0)
      setDraft((previous) => ({
        ...previous,
        files: [...previous.files, ...uploaded],
      }));
    for (const { file, error } of failed)
      toast.error(`«${file.name}»: ${errorMessage(error)}`);
  };

  /** Several picked at once count against the limit one after another */
  const addFiles = (picked: File[]) => {
    let attached = draft.files.length;
    const accepted: File[] = [];
    for (const file of picked) {
      const rejection = fileRejection(file.size, attached, MAX_MAILING_FILES);
      if (rejection) {
        toast.error(`«${file.name}»: ${rejection}`);
        continue;
      }
      attached += 1;
      accepted.push(file);
    }
    if (accepted.length > 0) void uploadBatch(accepted);
  };

  /** Album order: the file swaps places with its neighbour */
  const moveFile = (index: number, step: -1 | 1) =>
    setDraft((previous) => {
      const files = [...previous.files];
      const target = index + step;
      if (target < 0 || target >= files.length) return previous;
      files.splice(target, 0, ...files.splice(index, 1));
      return { ...previous, files };
    });

  const removeFile = (id: number) =>
    set(
      "files",
      draft.files.filter((file) => file.id !== id),
    );

  /** New chats get ids from the response; edits made meanwhile stay */
  const save = (onSaved: (mailing: Mailing) => void) =>
    saveMailing.mutate(omitUnchangedPause(input, base.chats), {
      onSuccess: (result) => {
        const stored = draftFromMailing(result);
        setDraft((latest) => mergeMailing(latest, draft, stored));
        setBase(stored);
        setErrors({});
        onSaved(result);
      },
      onError: (error) => {
        setErrors(firstMessages(error));
        toast.error(errorMessage(error));
      },
    });

  return {
    draft,
    errors,
    set,
    addChat,
    updateChat,
    removeChat,
    addFiles,
    moveFile,
    removeFile,
    save,
    isDirty: JSON.stringify(input) !== JSON.stringify(inputFromDraft(base)),
    isUploading: uploadingBatches > 0,
    isSaving: saveMailing.isPending,
  };
}

export type MailingForm = ReturnType<typeof useMailingForm>;

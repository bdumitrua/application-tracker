import { useState } from "react";
import { fileRejection } from "@/lib/actionFiles";
import { ApiError, errorMessage } from "@/lib/api";
import { useResumeMutations, useUploadResumeFile } from "@/lib/queries";
import {
  draftFromVersion,
  inputFromDraft,
  mergeSavedVersion,
  type ResumeDraft,
} from "@/lib/resumeDraft";
import { toast } from "@/lib/toast";
import type { ResumeVersion } from "@/lib/types";
import { uploadAll } from "@/lib/uploads";

/**
 * The card's form over the current version. Picked files upload at once and
 * join the next version on save; «Сохранить» makes a version only when the
 * content changed. Edits made while a save runs stay in the form.
 */
export function useResumeForm(resumeId: number, current: ResumeVersion) {
  const [draft, setDraft] = useState<ResumeDraft>(() =>
    draftFromVersion(current),
  );
  /** the version the draft is compared with */
  const [base, setBase] = useState(current);
  const [uploadingBatches, setUploadingBatches] = useState(0);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const upload = useUploadResumeFile();
  const { saveVersion } = useResumeMutations();
  const input = inputFromDraft(draft);
  const isDirty =
    JSON.stringify(input) !==
    JSON.stringify(inputFromDraft(draftFromVersion(base)));

  // saved in another tab: fields not touched here follow the newer version
  if (current.number > base.number) {
    setBase(current);
    setDraft(mergeSavedVersion(draft, draftFromVersion(base), current));
  }

  const set = <K extends keyof ResumeDraft>(key: K, value: ResumeDraft[K]) =>
    setDraft((previous) => ({ ...previous, [key]: value }));

  const uploadBatch = async (files: File[]) => {
    // the mutation's own isPending says nothing about files that wait for their turn
    setUploadingBatches((count) => count + 1);
    const { uploaded, failed } = await uploadAll(files, (file) =>
      upload.mutateAsync({ resumeId, file }),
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
      const rejection = fileRejection(file.size, attached);
      if (rejection) {
        toast.error(`«${file.name}»: ${rejection}`);
        continue;
      }
      attached += 1;
      accepted.push(file);
    }
    if (accepted.length > 0) void uploadBatch(accepted);
  };

  const removeFile = (id: number) =>
    set(
      "files",
      draft.files.filter((file) => file.id !== id),
    );

  const save = () =>
    saveVersion.mutate(
      { id: resumeId, input },
      {
        onSuccess: (version) => {
          setErrors({});
          if (version.number === base.number) {
            toast.success("Изменений нет");
            return;
          }
          setBase(version);
          setDraft((latest) => mergeSavedVersion(latest, draft, version));
          toast.success(`Сохранено — версия ${version.number}`);
        },
        onError: (error) => {
          const fieldErrors =
            error instanceof ApiError ? error.fieldErrors : {};
          setErrors(
            Object.fromEntries(
              Object.entries(fieldErrors).map(([key, list]) => [
                key,
                list[0] ?? "",
              ]),
            ),
          );
          toast.error(errorMessage(error));
        },
      },
    );

  return {
    draft,
    errors,
    set,
    addFiles,
    removeFile,
    save,
    isDirty,
    isUploading: uploadingBatches > 0,
    isSaving: saveVersion.isPending,
  };
}

export type ResumeForm = ReturnType<typeof useResumeForm>;

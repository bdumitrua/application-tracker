import { useState } from "react";
import { fileRejection } from "@/lib/actionFiles";
import { errorMessage } from "@/lib/api";
import { useDeleteActionFile, useUploadActionFile } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { ActionFile } from "@/lib/types";
import { inTurn } from "@/lib/uploads";

/** A row of the file list: saved files have a download link */
export type TaskFileRow = {
  key: string;
  name: string;
  size: number;
  href: string | null;
};

type PendingFile = { key: string; file: File };

// crypto.randomUUID() exists only on https or localhost, not on a LAN address
let nextKey = 1;

/**
 * Files of a test task. A saved action uploads at once; a new one keeps the
 * files until it is created, then `uploadPending` sends them.
 */
export function useTaskFiles(actionId: number | null, saved: ActionFile[]) {
  const [pending, setPending] = useState<PendingFile[]>([]);
  /** files on their way, the ones that wait for their turn too */
  const [uploading, setUploading] = useState(0);
  const upload = useUploadActionFile();
  const remove = useDeleteActionFile(actionId ?? 0);

  const rows: TaskFileRow[] = [
    ...saved.map((file) => ({
      key: `saved-${file.id}`,
      name: file.name,
      size: file.size,
      href: `/api/action-files/${file.id}`,
    })),
    ...pending.map(({ key, file }) => ({
      key,
      name: file.name,
      size: file.size,
      href: null,
    })),
  ];

  const send = (id: number, file: File, reason: (error: unknown) => string) => {
    setUploading((count) => count + 1);
    // mutate() would report only the last of several calls
    return inTurn(() => upload.mutateAsync({ actionId: id, file }))
      .catch((error: unknown) => toast.error(reason(error)))
      .finally(() => setUploading((count) => count - 1));
  };

  /** Several picked at once count against the limit one after another */
  const add = (picked: File[]) => {
    let attached = rows.length;
    for (const file of picked) {
      const rejection = fileRejection(file.size, attached);
      if (rejection) {
        toast.error(`«${file.name}»: ${rejection}`);
        continue;
      }
      attached += 1;
      if (actionId === null) {
        setPending((list) => [...list, { key: `pending-${nextKey++}`, file }]);
        continue;
      }
      void send(actionId, file, errorMessage);
    }
  };

  const removeRow = (key: string) => {
    const savedFile = saved.find((file) => `saved-${file.id}` === key);
    if (!savedFile) {
      setPending((list) => list.filter((item) => item.key !== key));
      return;
    }
    remove.mutate(savedFile.id, {
      onError: (error) => toast.error(errorMessage(error)),
    });
  };

  /** One by one: a failed file is reported and the rest still go */
  const uploadPending = async (createdId: number) => {
    for (const { file } of pending) {
      await send(
        createdId,
        file,
        (error) => `«${file.name}» не загрузился: ${errorMessage(error)}`,
      );
    }
    setPending([]);
  };

  return {
    rows,
    add,
    remove: removeRow,
    uploadPending,
    hasPending: pending.length > 0,
    isBusy: uploading > 0 || remove.isPending,
  };
}

export type TaskFiles = ReturnType<typeof useTaskFiles>;

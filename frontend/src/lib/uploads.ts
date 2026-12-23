export type UploadResult<T> = {
  uploaded: T[];
  failed: { file: File; error: unknown }[];
};

let lastUpload: Promise<unknown> = Promise.resolve();

/**
 * Starts an upload once every earlier one has ended, well or not. The server
 * gives each a limited time, so files sent together over a slow line would all
 * run out of it.
 */
export function inTurn<T>(upload: () => Promise<T>): Promise<T> {
  const result = lastUpload.then(upload);
  lastUpload = result.catch(() => undefined);
  return result;
}

/** Sends the files one after another; both lists keep the picked order */
export async function uploadAll<T>(
  files: File[],
  upload: (file: File) => Promise<T>,
): Promise<UploadResult<T>> {
  const outcomes = await Promise.all(
    files.map((file) =>
      inTurn(() => upload(file)).then(
        (value) => ({ isDone: true as const, value }),
        (error: unknown) => ({ isDone: false as const, file, error }),
      ),
    ),
  );
  const result: UploadResult<T> = { uploaded: [], failed: [] };
  for (const outcome of outcomes) {
    if (outcome.isDone) result.uploaded.push(outcome.value);
    else result.failed.push({ file: outcome.file, error: outcome.error });
  }
  return result;
}

export type UploadResult<T> = {
  uploaded: T[];
  failed: { file: File; error: unknown }[];
};

/** Sends the files in parallel; both lists keep the picked order, whatever finished first */
export async function uploadAll<T>(
  files: File[],
  upload: (file: File) => Promise<T>,
): Promise<UploadResult<T>> {
  const outcomes = await Promise.all(
    files.map((file) =>
      upload(file).then(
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

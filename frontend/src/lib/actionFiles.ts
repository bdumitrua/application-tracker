// Files of a test task, a resume version or a mailing; the limits mirror the
// backend (UploadFileRequest, ActionFileService, SaveResumeVersionRequest)

export const MAX_ACTION_FILES = 5;
const MAX_FILE_BYTES = 20 * 1024 * 1024;

const SIZE_UNITS = ["Б", "КБ", "МБ", "ГБ"];

export function fileSizeLabel(bytes: number): string {
  let value = bytes;
  let unit = 0;
  while (value >= 1024 && unit < SIZE_UNITS.length - 1) {
    value /= 1024;
    unit += 1;
  }
  const amount = value.toLocaleString("ru-RU", { maximumFractionDigits: 1 });
  return `${amount} ${SIZE_UNITS[unit]}`;
}

/** Why a file cannot be attached next to `attached` others, or null */
export function fileRejection(
  size: number,
  attached: number,
  max: number = MAX_ACTION_FILES,
): string | null {
  if (attached >= max) {
    return `Можно прикрепить не больше ${max} файлов.`;
  }
  if (size > MAX_FILE_BYTES) return "Файл больше 20 МБ.";
  return null;
}

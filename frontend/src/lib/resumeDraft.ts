import type { ResumeFile, ResumeVersion, ResumeVersionInput } from "./types";

/** The card's form: the current version's content plus a note about the change */
export type ResumeDraft = {
  name: string;
  url: string;
  text: string;
  note: string;
  files: ResumeFile[];
};

export function draftFromVersion(version: ResumeVersion): ResumeDraft {
  return {
    name: version.name,
    url: version.url ?? "",
    text: version.text ?? "",
    note: "",
    files: version.files,
  };
}

/** Blank fields are sent as null, like the server stores them */
export function inputFromDraft(draft: ResumeDraft): ResumeVersionInput {
  const orNull = (value: string) => (value.trim() === "" ? null : value.trim());
  return {
    name: draft.name.trim(),
    url: orNull(draft.url),
    text: orNull(draft.text),
    note: orNull(draft.note),
    file_ids: draft.files.map((file) => file.id),
  };
}

/**
 * The draft once a newer version is known: the server's copy, except for the
 * fields changed since `before` (typed or attached while the save was running).
 */
export function mergeSavedVersion(
  draft: ResumeDraft,
  before: ResumeDraft,
  saved: ResumeVersion,
): ResumeDraft {
  const next = draftFromVersion(saved);
  const pick = <K extends keyof ResumeDraft>(key: K): ResumeDraft[K] =>
    draft[key] === before[key] ? next[key] : draft[key];
  return {
    name: pick("name"),
    url: pick("url"),
    text: pick("text"),
    note: pick("note"),
    files: pick("files"),
  };
}

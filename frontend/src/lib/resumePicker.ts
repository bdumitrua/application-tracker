import type { ApplicationResume, Resume } from "./types";

/** The name, marked when the resume is archived */
export function resumeLabel(resume: Resume): string {
  return resume.archived ? `${resume.name} · в архиве` : resume.name;
}

export type ResumeOption = { id: number; label: string };
export type SentResume = { id: number; label: string; href: string };

/** Archived resumes are offered only where they are already picked */
export function resumeOptions(
  resumes: Resume[],
  pickedIds: number[],
): ResumeOption[] {
  return resumes
    .filter((resume) => !resume.archived || pickedIds.includes(resume.id))
    .map((resume) => ({ id: resume.id, label: resumeLabel(resume) }));
}

/** "Backend · v3 от 12 нояб.": the version each saved pick was sent with */
// an unpicked resume in the unsaved draft is no longer shown
export function sentResumes(
  sent: ApplicationResume[],
  resumes: Resume[],
  pickedIds: number[],
): SentResume[] {
  return sent.flatMap((binding) => {
    const resume = resumes.find((item) => item.id === binding.id);
    if (!resume || !pickedIds.includes(resume.id)) return [];
    const date = new Date(binding.version_created_at).toLocaleDateString(
      "ru-RU",
      {
        day: "numeric",
        month: "short",
      },
    );
    return [
      {
        id: resume.id,
        label: `${resume.name} · v${binding.version_number} от ${date}`,
        href: `/resumes/${resume.id}?version=${binding.version_number}`,
      },
    ];
  });
}

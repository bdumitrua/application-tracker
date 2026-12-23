import { useResumeForm } from "@/hooks/useResumeForm";
import { useSaveShortcut } from "@/hooks/useSaveShortcut";
import { versionLabel } from "@/lib/resumeHistory";
import type { Resume, ResumeVersion } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { EditorHeader } from "../ui/EditorHeader";
import { ResumeActions } from "./ResumeActions";
import { ResumeContentFields } from "./ResumeContentFields";
import { ResumeHistory } from "./ResumeHistory";

type Props = {
  resume: Resume;
  current: ResumeVersion;
  /** newest first, the current one included */
  versions: ResumeVersion[];
};

/** The card: the current version's form and the history below it */
export function ResumeEditor({ resume, current, versions }: Props) {
  const form = useResumeForm(resume.id, current);
  const canSave = form.isDirty && !form.isSaving && !form.isUploading;
  useSaveShortcut(form.isDirty);

  return (
    <div className="flex flex-col">
      <EditorHeader
        title={form.draft.name || resume.name}
        subtitle={`${versionLabel(current.number, current.created_at)}${resume.archived ? " · в архиве" : ""}`}
        save={{
          isNew: false,
          isDirty: form.isDirty,
          canSave,
          isSaving: form.isSaving,
          onSave: () => canSave && form.save(),
        }}
        actions={<ResumeActions resume={resume} />}
      />
      <div className="mx-auto grid w-full max-w-7xl items-start gap-4 px-4 py-5 md:px-6 lg:grid-cols-[3fr_2fr]">
        <FormSection title="Текущая версия">
          <ResumeContentFields form={form} />
        </FormSection>
        <ResumeHistory resumeId={resume.id} versions={versions} />
      </div>
    </div>
  );
}

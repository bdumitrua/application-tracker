import { useSearchParams } from "react-router";
import { ResumeEditor } from "@/components/resume/ResumeEditor";
import { ResumeVersionView } from "@/components/resume/ResumeVersionView";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { useDictionaries, useResumeVersions } from "@/lib/queries";
import { parseRecordId } from "@/lib/recordId";

type Props = { id: number };

/** The card of a resume; ?version=N opens an old version read-only */
export function ResumeScreen({ id }: Props) {
  const [params] = useSearchParams();
  const versionNumber = parseRecordId(params.get("version") ?? undefined);
  const dictionaries = useDictionaries();
  const versions = useResumeVersions(id);
  const error = versions.error ?? dictionaries.error;

  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => {
          void versions.refetch();
          void dictionaries.refetch();
        }}
      />
    );
  }
  if (!versions.data || !dictionaries.data)
    return <StateMessage kind="loading" />;
  const resume = dictionaries.data.resumes.find((item) => item.id === id);
  const current = versions.data[0];
  if (!resume || !current)
    return <StateMessage kind="error" text="Резюме не найдено" />;

  const old =
    versionNumber === null
      ? undefined
      : versions.data.find((v) => v.number === versionNumber);
  if (old && old.number !== current.number) {
    return (
      <div className="mx-auto w-full max-w-4xl px-4 py-5 md:px-6 md:py-8">
        <ResumeVersionView
          resumeId={id}
          version={old}
          currentNumber={current.number}
        />
      </div>
    );
  }

  return (
    <ResumeEditor resume={resume} current={current} versions={versions.data} />
  );
}

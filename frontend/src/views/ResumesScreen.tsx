import { Plus } from "lucide-react";
import { useNavigate } from "react-router";
import { useState } from "react";
import { ResumeRow } from "@/components/resume/ResumeRow";
import { SortableRows } from "@/components/settings/SortableRows";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useDictionaries, useResumeMutations } from "@/lib/queries";
import { toast } from "@/lib/toast";

/** Active resumes in the order the application picker shows them, the archive below */
export function ResumesScreen() {
  const navigate = useNavigate();
  const dictionaries = useDictionaries();
  const { create, reorder } = useResumeMutations();
  const [newName, setNewName] = useState("");
  const onError = (error: unknown) => toast.error(errorMessage(error));

  const loadError = blockingError(dictionaries);
  if (loadError) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(loadError)}
        onRetry={() => void dictionaries.refetch()}
      />
    );
  }
  if (!dictionaries.data) return <StateMessage kind="loading" />;
  const active = dictionaries.data.resumes.filter((resume) => !resume.archived);
  const archived = dictionaries.data.resumes.filter(
    (resume) => resume.archived,
  );

  const handleCreate = () => {
    const name = newName.trim();
    if (name === "") return;
    create.mutate(name, {
      onSuccess: (resume) => navigate(`/resumes/${resume.id}`),
      onError,
    });
  };

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-6 md:py-8">
      <div>
        <h1 className="text-lg font-semibold md:text-xl">Резюме</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Каждое сохранение — новая версия; отклик помнит версию, с которой его
          отправили.
        </p>
      </div>
      <form
        className="flex gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          handleCreate();
        }}
      >
        <Input
          value={newName}
          onChange={(e) => setNewName(e.target.value)}
          placeholder="Название нового резюме"
        />
        <Button
          type="submit"
          disabled={newName.trim() === "" || create.isPending}
        >
          <Plus />
          Резюме
        </Button>
      </form>
      {active.length > 0 ? (
        <SortableRows
          items={active}
          onReorder={(ids) => reorder.mutate(ids, { onError })}
          renderRow={(resume) => <ResumeRow resume={resume} />}
        />
      ) : (
        <p className="text-sm text-fg-subtle">Резюме пока нет.</p>
      )}
      {archived.length > 0 ? (
        <details className="group">
          <summary className="cursor-pointer text-sm text-fg-muted hover:text-fg">
            Архив ({archived.length})
          </summary>
          <ul className="mt-2 flex flex-col gap-1.5">
            {archived.map((resume) => (
              <li
                key={resume.id}
                className="flex items-center gap-2 rounded-xl border border-border bg-surface-2 px-3 py-2"
              >
                <ResumeRow resume={resume} />
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}

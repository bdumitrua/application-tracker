import { Archive, ArchiveRestore, Trash2 } from "lucide-react";
import { useNavigate } from "react-router";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useResumeMutations } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { Resume } from "@/lib/types";
import { Button } from "../ui/Button";
import { ConfirmDialog } from "../ui/ConfirmDialog";

type Props = { resume: Resume };

/** Archive or restore; delete only while no application ever picked the resume */
export function ResumeActions({ resume }: Props) {
  const navigate = useNavigate();
  const { archive, remove } = useResumeMutations();
  const [isConfirming, setIsConfirming] = useState(false);
  const onError = (error: unknown) => toast.error(errorMessage(error));

  const handleArchive = () =>
    archive.mutate(
      { id: resume.id, isArchived: !resume.archived },
      {
        onSuccess: () =>
          toast.success(
            resume.archived ? "Резюме возвращено" : "Резюме в архиве",
          ),
        onError,
      },
    );

  const handleDelete = () =>
    remove.mutate(resume.id, {
      onSuccess: () => {
        toast.success("Резюме удалено");
        navigate("/resumes", AFTER_SAVE);
      },
      onError,
    });

  return (
    <>
      <Button
        variant="ghost"
        size="icon"
        aria-label={resume.archived ? "Вернуть из архива" : "В архив"}
        title={resume.archived ? "Вернуть из архива" : "В архив"}
        disabled={archive.isPending}
        onClick={handleArchive}
      >
        {resume.archived ? <ArchiveRestore /> : <Archive />}
      </Button>
      {resume.can_delete ? (
        <Button
          variant="ghost"
          size="icon"
          aria-label="Удалить"
          title="Удалить"
          onClick={() => setIsConfirming(true)}
        >
          <Trash2 />
        </Button>
      ) : null}
      <ConfirmDialog
        isOpen={isConfirming}
        onOpenChange={setIsConfirming}
        title={`Удалить «${resume.name}»?`}
        description="Удалить резюме и все его версии и файлы?"
        confirmLabel="Удалить"
        isPending={remove.isPending}
        onConfirm={handleDelete}
      />
    </>
  );
}

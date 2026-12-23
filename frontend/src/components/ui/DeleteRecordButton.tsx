import { Trash2 } from "lucide-react";
import { useState } from "react";
import { Button } from "./Button";
import { ConfirmDialog } from "./ConfirmDialog";

type Props = {
  label: string;
  title: string;
  description: string;
  isPending: boolean;
  /** called on confirm; closes the dialog once it resolves to true */
  onConfirm: () => Promise<boolean>;
};

/** A trash button in an editor header with its confirmation */
export function DeleteRecordButton({
  label,
  title,
  description,
  isPending,
  onConfirm,
}: Props) {
  const [isConfirming, setIsConfirming] = useState(false);
  return (
    <>
      <Button
        size="icon"
        variant="ghost"
        aria-label={label}
        onClick={() => setIsConfirming(true)}
      >
        <Trash2 />
      </Button>
      <ConfirmDialog
        isOpen={isConfirming}
        onOpenChange={setIsConfirming}
        title={title}
        description={description}
        isPending={isPending}
        onConfirm={() =>
          void onConfirm().then((isDone) => isDone && setIsConfirming(false))
        }
      />
    </>
  );
}

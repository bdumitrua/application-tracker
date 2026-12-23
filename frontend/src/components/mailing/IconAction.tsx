import { LoaderCircle, type LucideIcon } from "lucide-react";
import { Button } from "../ui/Button";

type Props = {
  label: string;
  icon: LucideIcon;
  isPending?: boolean;
  disabled?: boolean;
  onClick: () => void;
};

/** An icon button of the card header; spins while its request runs */
export function IconAction({
  label,
  icon: Icon,
  isPending = false,
  disabled = false,
  onClick,
}: Props) {
  return (
    <Button
      variant="ghost"
      size="icon"
      aria-label={label}
      title={label}
      disabled={disabled || isPending}
      onClick={onClick}
    >
      {isPending ? <LoaderCircle className="animate-spin" /> : <Icon />}
    </Button>
  );
}

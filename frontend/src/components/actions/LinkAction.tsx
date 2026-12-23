import { ExternalLink } from "lucide-react";
import { safeHref } from "@/lib/format";

type Props = { value: string | null | undefined };

/** "Открыть" next to a field label when the value is a safe link */
export function LinkAction({ value }: Props) {
  const href = safeHref(value);
  if (!href) return null;
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      className="inline-flex items-center gap-1 text-xs text-accent hover:underline"
    >
      Открыть <ExternalLink className="size-3" />
    </a>
  );
}

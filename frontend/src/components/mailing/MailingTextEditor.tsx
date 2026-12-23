import {
  Bold,
  Code,
  EyeOff,
  Italic,
  Link,
  SquareCode,
  Strikethrough,
  TextQuote,
  Underline,
  type LucideIcon,
} from "lucide-react";
import { useRef } from "react";
import { applyFormat, type FormatKind } from "@/lib/mailingText";
import type { MailingFormat } from "@/lib/types";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { Textarea } from "../ui/Textarea";

type Props = {
  format: MailingFormat;
  text: string;
  error?: string;
  onChange: (text: string) => void;
};

const TOOLS: { kind: FormatKind; label: string; icon: LucideIcon }[] = [
  { kind: "bold", label: "Жирный", icon: Bold },
  { kind: "italic", label: "Курсив", icon: Italic },
  { kind: "underline", label: "Подчёркнутый", icon: Underline },
  { kind: "strikethrough", label: "Зачёркнутый", icon: Strikethrough },
  { kind: "code", label: "Код", icon: Code },
  { kind: "pre", label: "Блок кода", icon: SquareCode },
  { kind: "link", label: "Ссылка", icon: Link },
  { kind: "quote", label: "Цитата", icon: TextQuote },
  { kind: "spoiler", label: "Спойлер", icon: EyeOff },
];

const PLACEHOLDERS: Record<MailingFormat, string> = {
  plain: "Текст сообщения",
  markdown: "**Backend-разработчик**, PHP и Go. [Резюме](https://…)",
  html: "<b>Backend-разработчик</b>, PHP и Go",
};

/** MAIL-4: the text with a toolbar that inserts the format's markup */
export function MailingTextEditor({ format, text, error, onChange }: Props) {
  const area = useRef<HTMLTextAreaElement>(null);

  const handleTool = (kind: FormatKind) => {
    const element = area.current;
    if (!element) return;
    const edit = applyFormat(
      format,
      kind,
      text,
      element.selectionStart,
      element.selectionEnd,
    );
    onChange(edit.text);
    // the new value renders first, then the selection can be placed in it
    requestAnimationFrame(() => {
      element.focus();
      element.setSelectionRange(edit.start, edit.end);
    });
  };

  return (
    <Field label="Текст" error={error}>
      {format === "plain" ? null : (
        <div className="flex flex-wrap gap-0.5" role="toolbar">
          {TOOLS.map(({ kind, label, icon: Icon }) => (
            <Button
              key={kind}
              variant="ghost"
              size="icon-sm"
              aria-label={label}
              title={label}
              onClick={() => handleTool(kind)}
            >
              <Icon />
            </Button>
          ))}
        </div>
      )}
      <Textarea
        ref={area}
        value={text}
        onChange={(e) => onChange(e.target.value)}
        placeholder={PLACEHOLDERS[format]}
        className="max-h-[70vh] min-h-48 font-mono"
      />
    </Field>
  );
}

import { safeHref } from "@/lib/format";
import type { CompanyContact } from "@/lib/types";

type Props = { contact: CompanyContact };

/** "Анна, HR — t.me/anna"; the value is a link when it is a URL or mailto */
export function ContactValue({ contact }: Props) {
  const href = safeHref(contact.value);
  return (
    <span className="min-w-0 truncate">
      <span className="text-fg">{contact.name}</span>
      {contact.value ? (
        <>
          <span className="text-fg-subtle"> — </span>
          {href ? (
            <a
              href={href}
              target="_blank"
              rel="noreferrer"
              className="text-accent hover:underline"
            >
              {contact.value}
            </a>
          ) : (
            <span className="text-fg-muted">{contact.value}</span>
          )}
        </>
      ) : null}
    </span>
  );
}

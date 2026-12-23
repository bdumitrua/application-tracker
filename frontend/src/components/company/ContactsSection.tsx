import { ArrowDown, ArrowUp, Plus, X } from "lucide-react";
import type { CompanyForm } from "@/hooks/useCompanyForm";
import { contactKey, moveItem, newContact } from "@/lib/companyDraft";
import { errorAt } from "@/lib/fieldErrors";
import type { ContactInput } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { Input } from "../ui/Input";

type Props = { form: CompanyForm };

/** The company's contacts; an application links some of them */
export function ContactsSection({ form }: Props) {
  const contacts = form.draft.contacts;
  const setContacts = (next: ContactInput[]) => form.set("contacts", next);
  const errorOf = (contact: ContactInput) =>
    errorAt(form.errors, `contacts.${contactKey(contact)}`);

  const handleChange = (index: number, part: Partial<ContactInput>) =>
    setContacts(
      contacts.map((contact, i) =>
        i === index ? { ...contact, ...part } : contact,
      ),
    );

  return (
    <FormSection
      title="Контакты"
      action={
        <Button
          size="sm"
          variant="ghost"
          onClick={() => setContacts([...contacts, newContact()])}
        >
          <Plus />
          Контакт
        </Button>
      }
    >
      {contacts.length === 0 ? (
        <p className="text-sm text-fg-subtle">
          Рекрутеры, HR, руководители — их можно выбрать в отклике.
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {contacts.map((contact, index) => (
            <li key={contactKey(contact)} className="flex flex-col gap-1">
              <div className="flex items-center gap-1.5">
                <Input
                  value={contact.name}
                  onChange={(e) =>
                    handleChange(index, { name: e.target.value })
                  }
                  aria-invalid={Boolean(
                    form.errors[`contacts.${contactKey(contact)}.name`],
                  )}
                  placeholder="Анна, HR"
                  autoFocus={contact.id === undefined && contact.name === ""}
                  className="min-w-0 flex-1"
                />
                <Input
                  value={contact.value ?? ""}
                  onChange={(e) =>
                    handleChange(index, { value: e.target.value })
                  }
                  placeholder="t.me/anna, почта, телефон"
                  className="min-w-0 flex-[1.4]"
                />
                <div className="flex shrink-0">
                  <Button
                    size="icon-sm"
                    variant="ghost"
                    aria-label="Выше"
                    disabled={index === 0}
                    onClick={() => setContacts(moveItem(contacts, index, -1))}
                    className="hidden sm:inline-flex"
                  >
                    <ArrowUp />
                  </Button>
                  <Button
                    size="icon-sm"
                    variant="ghost"
                    aria-label="Ниже"
                    disabled={index === contacts.length - 1}
                    onClick={() => setContacts(moveItem(contacts, index, 1))}
                    className="hidden sm:inline-flex"
                  >
                    <ArrowDown />
                  </Button>
                  <Button
                    size="icon-sm"
                    variant="ghost"
                    aria-label="Удалить контакт"
                    onClick={() =>
                      setContacts(contacts.filter((_, i) => i !== index))
                    }
                  >
                    <X />
                  </Button>
                </div>
              </div>
              {errorOf(contact) ? (
                <span className="text-xs text-danger">{errorOf(contact)}</span>
              ) : null}
            </li>
          ))}
        </ul>
      )}
    </FormSection>
  );
}

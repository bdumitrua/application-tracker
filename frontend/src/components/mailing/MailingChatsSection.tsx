import { Plus } from "lucide-react";
import { useState } from "react";
import type { MailingForm } from "@/hooks/useMailingForm";
import type { Mailing } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { DialogPicker } from "./DialogPicker";
import { MailingChatRow } from "./MailingChatRow";

type Props = { form: MailingForm; mailing: Mailing | null };

/** The chats of the mailing with their own settings (MAIL-9 … MAIL-11) */
export function MailingChatsSection({ form, mailing }: Props) {
  const [isPicking, setIsPicking] = useState(false);
  const { draft, errors } = form;
  const errorOf = (prefix: string) =>
    Object.entries(errors).find(
      ([key]) => key === prefix || key.startsWith(`${prefix}.`),
    )?.[1];

  return (
    <FormSection
      title="Чаты"
      className="min-w-0"
      action={
        <Button variant="ghost" size="sm" onClick={() => setIsPicking(true)}>
          <Plus />
          Добавить чат
        </Button>
      }
    >
      {draft.chats.length > 0 ? (
        <ul className="flex flex-col gap-2">
          {draft.chats.map((chat, index) => (
            <MailingChatRow
              key={chat.id ?? `${chat.peer_id}:${chat.topic_id ?? ""}`}
              chat={chat}
              server={mailing?.chats.find((saved) => saved.id === chat.id)}
              mailingSchedule={draft.schedule}
              error={errorOf(`chats.${index}`)}
              onChange={(patch) => form.updateChat(index, patch)}
              onRemove={() => form.removeChat(index)}
            />
          ))}
        </ul>
      ) : (
        <p className="text-sm text-fg-subtle">
          Добавьте каналы или группы, куда отправлять.
        </p>
      )}
      {errors.chats ? (
        <p className="mt-2 text-xs text-danger">{errors.chats}</p>
      ) : null}
      <DialogPicker
        isOpen={isPicking}
        onOpenChange={setIsPicking}
        chats={draft.chats}
        onPick={(chat) => {
          form.addChat(chat);
          setIsPicking(false);
        }}
      />
    </FormSection>
  );
}

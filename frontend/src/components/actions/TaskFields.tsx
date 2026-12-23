import type { ActionForm } from "@/hooks/useActionForm";
import type { TaskFiles } from "@/hooks/useTaskFiles";
import { CONTACT_CHANNEL_LABELS } from "@/lib/labels";
import { CONTACT_CHANNELS } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { LinkAction } from "./LinkAction";
import { TestTaskFields } from "./TestTaskFields";

type Props = { form: ActionForm; files: TaskFiles };

/** Fields of a test task, a reach-out, and a follow-up */
export function TaskFields({ form, files }: Props) {
  const { draft, errors, setDetail } = form;
  const details = draft.details;

  if (draft.type === "test_task") {
    return <TestTaskFields form={form} files={files} />;
  }

  if (draft.type === "reach_out") {
    return (
      <div className="grid gap-4">
        <Field label="Зачем" error={errors["details.purpose"]}>
          <Input
            value={details.purpose ?? ""}
            onChange={(e) => setDetail("purpose", e.target.value)}
            placeholder="Уточнить статус, поблагодарить за собеседование…"
          />
        </Field>
        <Field label="Канал" error={errors["details.channel"]}>
          <div className="flex flex-wrap gap-1.5">
            {CONTACT_CHANNELS.map((channel) => (
              <Chip
                key={channel}
                isActive={details.channel === channel}
                onClick={() =>
                  setDetail(
                    "channel",
                    details.channel === channel ? null : channel,
                  )
                }
              >
                {CONTACT_CHANNEL_LABELS[channel]}
              </Chip>
            ))}
          </div>
        </Field>
      </div>
    );
  }

  return (
    <Field
      label="Ссылка"
      error={errors["details.url"]}
      action={<LinkAction value={details.url} />}
    >
      <Input
        type="url"
        value={details.url ?? ""}
        onChange={(e) => setDetail("url", e.target.value)}
        placeholder="Письмо, чат, страница вакансии"
      />
    </Field>
  );
}

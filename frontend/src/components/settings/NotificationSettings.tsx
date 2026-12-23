import { Send } from "lucide-react";
import { useSettingsDraft } from "@/hooks/useSettingsDraft";
import { ApiError, errorMessage } from "@/lib/api";
import { useSaveSettings, useSendTestNotification } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { Settings } from "@/lib/types";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { OptionPicker } from "../ui/OptionPicker";
import { ReminderDefaults } from "./ReminderDefaults";
import { SettingsSection } from "./SettingsSection";
import { TelegramStatus } from "./TelegramStatus";

type Props = { settings: Settings };

const ZONES = Intl.supportedValuesOf("timeZone");

/** Timezone, all-day reminder time, Telegram, and default reminders per type */
export function NotificationSettings({ settings }: Props) {
  const draft = useSettingsDraft(settings);
  const save = useSaveSettings();
  const test = useSendTestNotification();
  const chatIdError =
    save.error instanceof ApiError
      ? save.error.fieldErrors.telegram_chat_id?.[0]
      : undefined;
  const zoneIndex = ZONES.indexOf(draft.draft.timezone ?? "");

  const handleSave = () =>
    save.mutate(draft.input, {
      onSuccess: () => {
        draft.markSaved();
        toast.success("Настройки сохранены");
      },
      onError: (error) => toast.error(errorMessage(error)),
    });

  const handleTest = () =>
    test.mutate(undefined, {
      onSuccess: () => toast.success("Тестовое сообщение отправлено"),
      onError: (error) => toast.error(errorMessage(error)),
    });

  return (
    <SettingsSection
      title="Уведомления"
      description="Напоминания о задачах приходят в Telegram."
      action={
        <Button
          size="sm"
          variant="primary"
          disabled={!draft.isDirty || save.isPending}
          onClick={handleSave}
        >
          Сохранить
        </Button>
      }
    >
      <div className="flex flex-col gap-4">
        <TelegramStatus isConfigured={settings.telegram_configured}>
          <Button size="sm" disabled={test.isPending} onClick={handleTest}>
            <Send />
            Отправить тестовое сообщение
          </Button>
        </TelegramStatus>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field
            label="Часовой пояс"
            hint="В нём считаются даты задач и напоминаний"
          >
            <OptionPicker
              options={ZONES.map((zone, index) => ({ id: index, label: zone }))}
              value={zoneIndex >= 0 ? [zoneIndex] : []}
              onChange={(ids) =>
                draft.set("timezone", ZONES[ids[0] ?? -1] ?? null)
              }
              isMultiple={false}
              placeholder="Не выбран"
            />
          </Field>
          <Field
            label="Напоминания о задачах на весь день"
            hint="Во сколько приходят, если у задачи нет времени"
          >
            <Input
              type="time"
              value={draft.draft.all_day_reminder_time}
              onChange={(e) =>
                draft.set("all_day_reminder_time", e.target.value || "10:00")
              }
            />
          </Field>
          <Field
            label="Chat ID"
            error={chatIdError}
            hint="Число пришлёт @userinfobot; своему боту сначала отправьте /start"
          >
            <Input
              value={draft.draft.telegram_chat_id}
              onChange={(e) => draft.set("telegram_chat_id", e.target.value)}
              autoComplete="off"
              aria-invalid={chatIdError ? true : undefined}
            />
          </Field>
        </div>
        <ReminderDefaults
          defaults={draft.draft.default_reminders}
          onChange={draft.setDefaults}
        />
      </div>
    </SettingsSection>
  );
}

import { useState } from "react";
import { ApiError, errorMessage } from "@/lib/api";
import { parseNumber } from "@/lib/applicationDraft";
import { useSaveSettings } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { Settings, SettingsInput } from "@/lib/types";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { SettingsSection } from "./SettingsSection";

type Props = { settings: Settings };

type Key =
  | "mailing_jitter_minutes"
  | "mailing_pause_min_seconds"
  | "mailing_pause_max_seconds"
  | "mailing_daily_limit"
  | "mailing_error_threshold";

/** Limits mirror the backend's validation (MAIL-28) */
const FIELDS: {
  key: Key;
  label: string;
  hint: string;
  min: number;
  max: number;
}[] = [
  {
    key: "mailing_jitter_minutes",
    label: "Случайный сдвиг, минут",
    hint: "Отправка уходит позже расписания на 0…N минут",
    min: 0,
    max: 120,
  },
  {
    key: "mailing_pause_min_seconds",
    label: "Пауза между чатами от, секунд",
    hint: "Чаты одной отправки идут в случайном порядке",
    min: 5,
    max: 3600,
  },
  {
    key: "mailing_pause_max_seconds",
    label: "Пауза между чатами до, секунд",
    hint: "Не меньше нижней границы",
    min: 5,
    max: 3600,
  },
  {
    key: "mailing_daily_limit",
    label: "Не больше постов в день",
    hint: "Сверх лимита отправка пропускается",
    min: 1,
    max: 500,
  },
  {
    key: "mailing_error_threshold",
    label: "Пауза чата после ошибок подряд",
    hint: "Столько ошибок подряд ставят чат на паузу",
    min: 1,
    max: 20,
  },
];

type Draft = Record<Key, string>;

function draftOf(settings: Settings): Draft {
  return {
    mailing_jitter_minutes: String(settings.mailing_jitter_minutes),
    mailing_pause_min_seconds: String(settings.mailing_pause_min_seconds),
    mailing_pause_max_seconds: String(settings.mailing_pause_max_seconds),
    mailing_daily_limit: String(settings.mailing_daily_limit),
    mailing_error_threshold: String(settings.mailing_error_threshold),
  };
}

/** An empty field goes as 0 and gets the server's range message */
function inputOf(draft: Draft): SettingsInput {
  const value = (key: Key) => parseNumber(draft[key]) ?? 0;
  return {
    mailing_jitter_minutes: value("mailing_jitter_minutes"),
    mailing_pause_min_seconds: value("mailing_pause_min_seconds"),
    mailing_pause_max_seconds: value("mailing_pause_max_seconds"),
    mailing_daily_limit: value("mailing_daily_limit"),
    mailing_error_threshold: value("mailing_error_threshold"),
  };
}

/** MAIL-28: how carefully mailings send, for all of them */
export function MailingSettings({ settings }: Props) {
  const initial = draftOf(settings);
  const [draft, setDraft] = useState(initial);
  const [saved, setSaved] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string[]>>({});
  const save = useSaveSettings();
  const isDirty = JSON.stringify(draft) !== JSON.stringify(saved);

  const handleSave = () =>
    save.mutate(inputOf(draft), {
      onSuccess: (settingsNow) => {
        const stored = draftOf(settingsNow);
        setSaved(stored);
        // an empty field went as 0; what is typed meanwhile stays
        setDraft((latest) => (latest === draft ? stored : latest));
        setErrors({});
        toast.success("Настройки сохранены");
      },
      onError: (error) => {
        setErrors(error instanceof ApiError ? error.fieldErrors : {});
        toast.error(errorMessage(error));
      },
    });

  return (
    <SettingsSection
      title="Рассылки"
      description="Чтобы посты выглядели как ручные и Telegram не ограничил аккаунт."
      action={
        <Button
          size="sm"
          variant="primary"
          disabled={!isDirty || save.isPending}
          onClick={handleSave}
        >
          Сохранить
        </Button>
      }
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {FIELDS.map(({ key, label, hint, min, max }) => (
          <Field key={key} label={label} hint={hint} error={errors[key]?.[0]}>
            <Input
              type="number"
              inputMode="numeric"
              min={min}
              max={max}
              value={draft[key]}
              onChange={(e) => {
                setDraft((current) => ({ ...current, [key]: e.target.value }));
                // a message about the old values would outlive the fix
                setErrors({});
              }}
            />
          </Field>
        ))}
      </div>
    </SettingsSection>
  );
}

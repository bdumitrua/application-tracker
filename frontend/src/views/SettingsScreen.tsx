import { LogoutButton } from "@/components/layout/LogoutButton";
import { DictionarySettings } from "@/components/settings/DictionarySettings";
import { FieldSettings } from "@/components/settings/FieldSettings";
import { HhImportSettings } from "@/components/settings/HhImportSettings";
import { MailingSettings } from "@/components/settings/MailingSettings";
import { NotificationSettings } from "@/components/settings/NotificationSettings";
import { SettingsNav } from "@/components/settings/SettingsNav";
import { StateMessage } from "@/components/ui/StateMessage";
import { useSettingsTab } from "@/hooks/useSettingsTab";
import { errorMessage } from "@/lib/api";
import { fieldsOf } from "@/lib/applicationDraft";
import { blockingError } from "@/lib/loadState";
import { useDictionaries, useSettings } from "@/lib/queries";

/** Settings split into categories; the open one is kept in the location hash */
export function SettingsScreen() {
  const dictionaries = useDictionaries();
  const settings = useSettings();
  const { tab, setTab } = useSettingsTab();

  const error = blockingError(dictionaries);
  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => void dictionaries.refetch()}
      />
    );
  }
  if (!dictionaries.data) return <StateMessage kind="loading" />;
  const { statuses, sources } = dictionaries.data;

  return (
    <div className="mx-auto w-full max-w-6xl px-4 py-5 md:px-6 md:py-8">
      <div className="mb-4 flex items-center justify-between gap-4 md:mb-6">
        <h1 className="text-lg font-semibold md:text-xl">Настройки</h1>
        {/* phones have no sidebar, so signing out lives here */}
        <LogoutButton className="h-11 md:hidden" />
      </div>
      <div className="flex flex-col gap-4 md:flex-row md:items-start md:gap-8">
        <SettingsNav tab={tab} onChange={setTab} />
        <div className="flex min-w-0 flex-1 flex-col gap-4">
          <div hidden={tab !== "notifications"}>
            {settings.data ? (
              <NotificationSettings
                // the zone may be set automatically after the page opened
                key={settings.data.timezone ?? "none"}
                settings={settings.data}
              />
            ) : settings.error ? (
              <p className="text-sm text-danger">
                {errorMessage(settings.error)}
              </p>
            ) : (
              <StateMessage kind="loading" />
            )}
          </div>
          <div
            hidden={tab !== "board"}
            className="grid items-start gap-4 xl:grid-cols-2"
          >
            <DictionarySettings
              kind="stages"
              title="Статусы"
              description="Колонки доски, слева направо."
              items={statuses}
              deleteNote="Сначала перенесите отклики в другой статус."
            />
            <DictionarySettings
              kind="sources"
              title="Источники"
              description="Откуда пришла вакансия."
              items={sources}
              deleteNote="У этих откликов источник очистится."
            />
          </div>
          <div hidden={tab !== "fields"} className="flex flex-col gap-4">
            <FieldSettings
              scope="application"
              fields={fieldsOf(dictionaries.data, "application")}
            />
            <FieldSettings
              scope="company"
              fields={fieldsOf(dictionaries.data, "company")}
            />
            <FieldSettings
              scope="action"
              fields={fieldsOf(dictionaries.data, "action")}
            />
          </div>
          <div hidden={tab !== "import"}>
            <HhImportSettings />
          </div>
          <div hidden={tab !== "mailings"}>
            {settings.data ? (
              <MailingSettings settings={settings.data} />
            ) : settings.error ? (
              <p className="text-sm text-danger">
                {errorMessage(settings.error)}
              </p>
            ) : (
              <StateMessage kind="loading" />
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

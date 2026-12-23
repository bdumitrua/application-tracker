import {
  Bell,
  Download,
  KanbanSquare,
  ListPlus,
  Send,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/cn";
import { SETTINGS_TABS, type SettingsTab } from "@/lib/settingsTabs";
import { Chip } from "../ui/Chip";

const TABS: Record<
  SettingsTab,
  { label: string; hint: string; icon: LucideIcon }
> = {
  notifications: {
    label: "Уведомления",
    hint: "Telegram, часовой пояс, напоминания",
    icon: Bell,
  },
  board: { label: "Доска", hint: "Статусы и источники", icon: KanbanSquare },
  fields: {
    label: "Поля",
    hint: "Отклики, компании, задачи",
    icon: ListPlus,
  },
  import: { label: "Импорт", hint: "Вакансии с hh.ru", icon: Download },
  mailings: {
    label: "Рассылки",
    hint: "Паузы, сдвиг, лимиты",
    icon: Send,
  },
};

type Props = { tab: SettingsTab; onChange: (tab: SettingsTab) => void };

/** Settings categories: chips on phones, a side list on wider screens */
export function SettingsNav({ tab, onChange }: Props) {
  return (
    <>
      <div className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-1 md:hidden">
        {SETTINGS_TABS.map((id) => {
          const Icon = TABS[id].icon;
          return (
            <Chip
              key={id}
              isActive={tab === id}
              onClick={() => onChange(id)}
              className="shrink-0"
            >
              <Icon className="size-3.5" />
              {TABS[id].label}
            </Chip>
          );
        })}
      </div>
      <nav className="sticky top-8 hidden w-60 shrink-0 flex-col gap-1 md:flex">
        {SETTINGS_TABS.map((id) => {
          const Icon = TABS[id].icon;
          const isActive = tab === id;
          return (
            <button
              key={id}
              type="button"
              aria-current={isActive ? "page" : undefined}
              onClick={() => onChange(id)}
              className={cn(
                "flex items-start gap-3 rounded-xl px-3 py-2.5 text-left transition-colors outline-none focus-visible:ring-2 focus-visible:ring-accent/60",
                isActive
                  ? "bg-surface-3 text-fg"
                  : "text-fg-muted hover:bg-surface-2 hover:text-fg",
              )}
            >
              <Icon
                className={cn(
                  "mt-0.5 size-4 shrink-0",
                  isActive && "text-accent",
                )}
              />
              <span className="min-w-0">
                <span className="block text-sm font-medium">
                  {TABS[id].label}
                </span>
                <span className="block text-xs text-fg-subtle">
                  {TABS[id].hint}
                </span>
              </span>
            </button>
          );
        })}
      </nav>
    </>
  );
}

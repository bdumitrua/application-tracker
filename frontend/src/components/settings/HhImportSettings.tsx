import { Download } from "lucide-react";
import { useEffect, useRef } from "react";
import { hhBookmarklet } from "@/lib/hhImport";
import { SettingsSection } from "./SettingsSection";

export function HhImportSettings() {
  const link = useRef<HTMLAnchorElement>(null);

  useEffect(() => {
    // React blocks javascript: URLs in href, and the origin is known only in
    // the browser; this one is our own code, not user data
    link.current?.setAttribute("href", hhBookmarklet(window.location.origin));
  }, []);

  return (
    <SettingsSection
      title="Импорт с hh.ru"
      description="Отклик и компания из вакансии на hh.ru без ручного ввода."
    >
      <ol className="mb-3 list-decimal pl-5 text-sm text-fg-muted">
        <li>Перетащите кнопку ниже на панель закладок браузера.</li>
        <li>Откройте вакансию на hh.ru и нажмите эту закладку.</li>
        <li>
          В новой вкладке проверьте данные вакансии и нажмите «Добавить»: отклик
          появится в первой колонке доски и откроется. Если вакансия уже
          добавлена, откроется её отклик.
        </li>
      </ol>
      <a
        ref={link}
        onClick={(event) => event.preventDefault()}
        className="inline-flex cursor-grab items-center gap-2 rounded-lg border border-border bg-surface-2 px-3 py-1.5 text-sm font-medium"
      >
        <Download className="size-4" />В трекер
      </a>
    </SettingsSection>
  );
}

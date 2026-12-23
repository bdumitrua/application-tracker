import { LoaderCircle } from "lucide-react";
import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { Button } from "@/components/ui/Button";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { decodeHhPayload, hhPreview, toHhImportInput } from "@/lib/hhImport";
import { useImportHhVacancy } from "@/lib/queries";

/**
 * Opened by the hh.ru bookmarklet. Any site can open this address too, so the
 * vacancy is only shown and nothing is sent before the user presses the button.
 */
export function HhImportScreen() {
  const navigate = useNavigate();
  const importVacancy = useImportHhVacancy();
  // read once: what the button sends is what the page shows
  const [input] = useState(() =>
    toHhImportInput(decodeHhPayload(window.location.hash)),
  );

  if (input === null) {
    return (
      <StateMessage
        kind="error"
        text="Не удалось прочитать вакансию. Откройте страницу вакансии на hh.ru и нажмите закладку ещё раз."
        action={
          <Link to="/board" className="text-sm text-accent">
            На доску
          </Link>
        }
      />
    );
  }

  const preview = hhPreview(input);
  const rows = [
    { label: "Компания", value: preview.company },
    { label: "Должность", value: preview.jobTitle },
    { label: "Зарплата", value: preview.salary ?? "Не указана" },
    { label: "Место", value: preview.place ?? "Не указано" },
  ];
  const handleAdd = () =>
    importVacancy.mutate(input, {
      onSuccess: (application) =>
        navigate(`/applications/${application.id}`, { replace: true }),
    });

  return (
    <div className="mx-auto flex w-full max-w-xl flex-col gap-5 px-4 py-5 md:px-6 md:py-8">
      <div>
        <h1 className="text-lg font-semibold md:text-xl">Вакансия с hh.ru</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Отклик появится в первой колонке доски. Если вакансия уже добавлена,
          откроется её отклик.
        </p>
      </div>
      <dl className="flex flex-col gap-3 rounded-xl border border-border bg-surface p-4">
        {rows.map(({ label, value }) => (
          <div key={label}>
            <dt className="text-xs font-medium text-fg-muted">{label}</dt>
            <dd className="text-sm wrap-anywhere">{value}</dd>
          </div>
        ))}
        <div>
          <dt className="text-xs font-medium text-fg-muted">Ссылка</dt>
          <dd className="text-sm wrap-anywhere">
            <a
              href={preview.link}
              target="_blank"
              rel="noreferrer"
              className="text-accent hover:underline"
            >
              {preview.link}
            </a>
          </dd>
        </div>
      </dl>
      {importVacancy.error ? (
        <p role="alert" className="text-sm text-danger">
          {errorMessage(importVacancy.error)}
        </p>
      ) : null}
      <div className="flex items-center gap-4">
        <Button
          variant="primary"
          disabled={importVacancy.isPending || importVacancy.isSuccess}
          onClick={handleAdd}
        >
          {importVacancy.isPending ? (
            <LoaderCircle className="animate-spin" />
          ) : null}
          Добавить
        </Button>
        <Link to="/board" className="text-sm text-fg-muted hover:text-fg">
          Отмена
        </Link>
      </div>
    </div>
  );
}

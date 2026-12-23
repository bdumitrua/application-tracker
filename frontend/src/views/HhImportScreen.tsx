import { Link, useNavigate } from "react-router";
import { useEffect, useRef, useState } from "react";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { decodeHhPayload, toHhImportInput } from "@/lib/hhImport";
import { useImportHhVacancy } from "@/lib/queries";

/** Opened by the hh.ru bookmarklet: creates the application and goes to it */
export function HhImportScreen() {
  const navigate = useNavigate();
  const importVacancy = useImportHhVacancy();
  const { mutate } = importVacancy;
  const isStarted = useRef(false);
  const [isUnreadable, setIsUnreadable] = useState(false);

  useEffect(() => {
    // Strict mode runs effects twice; the import must be sent once
    if (isStarted.current) return;
    isStarted.current = true;

    const input = toHhImportInput(decodeHhPayload(window.location.hash));
    if (input === null) {
      setIsUnreadable(true);
      return;
    }
    mutate(input, {
      onSuccess: (application) =>
        navigate(`/applications/${application.id}`, { replace: true }),
    });
  }, [mutate, navigate]);

  const back = (
    <Link to="/board" className="text-sm text-accent">
      На доску
    </Link>
  );
  if (isUnreadable) {
    return (
      <StateMessage
        kind="error"
        text="Не удалось прочитать вакансию. Откройте страницу вакансии на hh.ru и нажмите закладку ещё раз."
        action={back}
      />
    );
  }
  if (importVacancy.error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(importVacancy.error)}
        action={back}
      />
    );
  }
  return <StateMessage kind="loading" />;
}

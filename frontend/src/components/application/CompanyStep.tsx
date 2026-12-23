import { ArrowLeft, LoaderCircle } from "lucide-react";
import { useNavigate } from "react-router";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { draftFromCompany, newCompanyDraft } from "@/lib/companyDraft";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useCompany, useCompanyOptions } from "@/lib/queries";
import type { Dictionaries } from "@/lib/types";
import { Button } from "../ui/Button";
import { CancelLink } from "../ui/CancelLink";
import { CompanyFinder } from "./CompanyFinder";
import { CompanyStepForm } from "./CompanyStepForm";

type Props = {
  dictionaries: Dictionaries;
  /** status preselected from a board column, kept for step 2 */
  stageId: number | null;
};

type Picked = { kind: "existing"; id: number } | { kind: "new"; name: string };

/** Step 1 of a new application: the company */
export function CompanyStep({ dictionaries, stageId }: Props) {
  const navigate = useNavigate();
  const [picked, setPicked] = useState<Picked | null>(null);
  const options = useCompanyOptions();
  const company = useCompany(picked?.kind === "existing" ? picked.id : null);
  const countries = options.data?.countries ?? [];

  const handleDone = (companyId: number) => {
    const stage = stageId === null ? "" : `&stage=${stageId}`;
    navigate(`/applications/new?company=${companyId}${stage}`, AFTER_SAVE);
  };

  const renderBody = () => {
    if (picked === null) {
      if (options.error)
        return (
          <p className="text-sm text-danger">{errorMessage(options.error)}</p>
        );
      if (!options.data)
        return <LoaderCircle className="size-5 animate-spin text-fg-subtle" />;
      return (
        <CompanyFinder
          companies={options.data.companies}
          onPick={(id) => setPicked({ kind: "existing", id })}
          onCreate={(name) => setPicked({ kind: "new", name })}
        />
      );
    }
    if (picked.kind === "new") {
      return (
        <CompanyStepForm
          initial={newCompanyDraft(dictionaries, picked.name)}
          companyId={null}
          dictionaries={dictionaries}
          countries={countries}
          onBack={() => setPicked(null)}
          onDone={handleDone}
        />
      );
    }
    if (company.error)
      return (
        <p className="text-sm text-danger">{errorMessage(company.error)}</p>
      );
    if (!company.data)
      return <LoaderCircle className="size-5 animate-spin text-fg-subtle" />;
    return (
      <CompanyStepForm
        key={company.data.id}
        initial={draftFromCompany(company.data)}
        companyId={company.data.id}
        dictionaries={dictionaries}
        countries={countries}
        onBack={() => setPicked(null)}
        onDone={handleDone}
      />
    );
  };

  return (
    <div className="flex min-h-full flex-col">
      <header className="sticky top-0 z-30 border-b border-border bg-bg/85 backdrop-blur">
        <div className="mx-auto flex w-full max-w-3xl items-center gap-3 px-4 py-3 md:px-6">
          <Button
            size="icon"
            variant="ghost"
            aria-label="Назад"
            onClick={() => navigate(-1)}
          >
            <ArrowLeft />
          </Button>
          <div className="min-w-0 flex-1">
            <h1 className="truncate text-base font-semibold md:text-lg">
              Новый отклик
            </h1>
            <p className="truncate text-xs text-fg-muted md:text-sm">
              Шаг 1 из 2 · компания
            </p>
          </div>
          <CancelLink href="/board" />
        </div>
      </header>
      <div className="mx-auto w-full max-w-3xl px-4 py-4 md:px-6 md:py-6">
        {renderBody()}
      </div>
    </div>
  );
}

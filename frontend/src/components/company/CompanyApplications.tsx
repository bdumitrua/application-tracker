import { Plus } from "lucide-react";
import { Link } from "react-router";
import { formatDate } from "@/lib/format";
import type { CompanyApplication, Status } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { buttonVariants } from "../ui/Button";
import { StageBadge } from "../ui/StageBadge";

type Props = {
  companyId: number;
  applications: CompanyApplication[];
  statuses: Status[];
};

/** The company's applications, newest activity first */
export function CompanyApplications({
  companyId,
  applications,
  statuses,
}: Props) {
  return (
    <FormSection
      title={`Отклики · ${applications.length}`}
      action={
        <Link
          to={`/applications/new?company=${companyId}`}
          className={buttonVariants({ size: "sm", variant: "ghost" })}
        >
          <Plus />
          Отклик
        </Link>
      }
    >
      {applications.length === 0 ? (
        <p className="text-sm text-fg-subtle">Откликов в эту компанию нет.</p>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {applications.map((application) => (
            <li key={application.id}>
              <Link
                to={`/applications/${application.id}`}
                className="flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-surface-2"
              >
                <span className="min-w-0 flex-1 truncate text-sm">
                  {application.job_title}
                </span>
                {application.applied_at ? (
                  <span className="hidden shrink-0 text-xs text-fg-subtle sm:inline">
                    {formatDate(application.applied_at)}
                  </span>
                ) : null}
                <StageBadge
                  status={statuses.find((s) => s.id === application.status_id)}
                />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </FormSection>
  );
}

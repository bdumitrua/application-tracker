import type { ActionForm } from "@/hooks/useActionForm";
import { EMPTY_FILTERS } from "@/lib/filters";
import { useApplications, useCompany, useCompanyOptions } from "@/lib/queries";
import { FormSection } from "../application/FormSection";
import { Field } from "../ui/Field";
import { OptionPicker } from "../ui/OptionPicker";

type Props = { form: ActionForm };

/** An application, a company, or nothing; contacts come from the company */
export function ActionBindingSection({ form }: Props) {
  const { draft, errors, set } = form;
  const applications = useApplications(EMPTY_FILTERS, {
    key: "updated_at",
    dir: "desc",
  });
  const companies = useCompanyOptions();
  const company = useCompany(draft.company_id);
  const companyList = companies.data?.companies ?? [];
  const nameOf = (id: number) =>
    companyList.find((c) => c.id === id)?.name ?? null;

  const handleApplication = (ids: number[]) => {
    const application = applications.data?.find((a) => a.id === ids[0]);
    form.changeBinding(
      application
        ? {
            applicationId: application.id,
            companyId: application.company.id,
            companyName: application.company.name,
          }
        : {
            applicationId: null,
            companyId: draft.company_id,
            companyName: draft.company_id ? nameOf(draft.company_id) : null,
          },
    );
  };

  const handleCompany = (ids: number[]) => {
    const companyId = ids[0] ?? null;
    const application = applications.data?.find(
      (a) => a.id === draft.application_id,
    );
    form.changeBinding({
      // an application of another company no longer fits
      applicationId:
        application && application.company.id === companyId
          ? application.id
          : null,
      companyId,
      companyName: companyId ? nameOf(companyId) : null,
    });
  };

  return (
    <FormSection title="Привязка">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Отклик" error={errors.application_id}>
          <OptionPicker
            options={(applications.data ?? []).map((a) => ({
              id: a.id,
              label: `${a.company.name} — ${a.job_title}`,
            }))}
            value={draft.application_id ? [draft.application_id] : []}
            onChange={handleApplication}
            isMultiple={false}
            placeholder="Без отклика"
          />
        </Field>
        <Field label="Компания" error={errors.company_id}>
          <OptionPicker
            options={companyList.map((c) => ({ id: c.id, label: c.name }))}
            value={draft.company_id ? [draft.company_id] : []}
            onChange={handleCompany}
            isMultiple={false}
            placeholder="Без компании"
          />
        </Field>
        {draft.company_id ? (
          <Field
            label="Контакты"
            error={errors.contact_ids}
            hint="Контакты добавляются на странице компании"
            className="sm:col-span-2"
          >
            <OptionPicker
              options={(company.data?.contacts ?? []).map((c) => ({
                id: c.id,
                label: c.value ? `${c.name} · ${c.value}` : c.name,
              }))}
              value={draft.contact_ids}
              onChange={(ids) => set("contact_ids", ids)}
              isMultiple
              placeholder="Не выбраны"
              emptyText="У компании нет контактов"
            />
          </Field>
        ) : null}
      </div>
    </FormSection>
  );
}

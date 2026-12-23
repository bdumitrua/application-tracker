import { fieldsOf } from "@/lib/applicationDraft";
import { toggleValue, type Filters } from "@/lib/filters";
import { useCompanyOptions } from "@/lib/queries";
import { resumeLabel } from "@/lib/resumePicker";
import { STAGE_COLOR_CLASSES, WORK_FORMAT_LABELS } from "@/lib/labels";
import { WORK_FORMATS, type Dictionaries } from "@/lib/types";
import { cn } from "@/lib/cn";
import { Chip } from "../ui/Chip";
import { Input } from "../ui/Input";
import { OptionPicker } from "../ui/OptionPicker";
import { CustomFieldFilters } from "./CustomFieldFilters";
import { FilterGroup } from "./FilterGroup";

type Props = {
  filters: Filters;
  onChange: (filters: Filters) => void;
  dictionaries: Dictionaries;
};

export function FilterFields({ filters, onChange, dictionaries }: Props) {
  const patch = (part: Partial<Filters>) => onChange({ ...filters, ...part });
  const companies = useCompanyOptions().data?.companies ?? [];

  return (
    <div className="flex flex-col gap-5">
      <FilterGroup title="Статус">
        {dictionaries.statuses.map((status) => (
          <Chip
            key={status.id}
            isActive={filters.stage.includes(status.id)}
            onClick={() =>
              patch({ stage: toggleValue(filters.stage, status.id) })
            }
          >
            <span
              className={cn(
                "size-2 rounded-full",
                STAGE_COLOR_CLASSES[status.color].dot,
              )}
            />
            {status.name}
          </Chip>
        ))}
      </FilterGroup>

      <FilterGroup title="Компания">
        <OptionPicker
          options={companies.map((c) => ({ id: c.id, label: c.name }))}
          value={filters.company}
          onChange={(company) => patch({ company })}
          isMultiple
          placeholder="Любая"
          emptyText="Компаний нет"
        />
      </FilterGroup>

      <FilterGroup title="Формат">
        {WORK_FORMATS.map((format) => (
          <Chip
            key={format}
            isActive={filters.format.includes(format)}
            onClick={() =>
              patch({ format: toggleValue(filters.format, format) })
            }
          >
            {WORK_FORMAT_LABELS[format]}
          </Chip>
        ))}
      </FilterGroup>

      {dictionaries.sources.length > 0 ? (
        <FilterGroup title="Источник">
          {dictionaries.sources.map((source) => (
            <Chip
              key={source.id}
              isActive={filters.source.includes(source.id)}
              onClick={() =>
                patch({ source: toggleValue(filters.source, source.id) })
              }
            >
              {source.name}
            </Chip>
          ))}
        </FilterGroup>
      ) : null}

      {dictionaries.resumes.length > 0 ? (
        <FilterGroup title="Резюме">
          {dictionaries.resumes.map((resume) => (
            <Chip
              key={resume.id}
              isActive={filters.resume.includes(resume.id)}
              onClick={() =>
                patch({ resume: toggleValue(filters.resume, resume.id) })
              }
            >
              {resumeLabel(resume)}
            </Chip>
          ))}
        </FilterGroup>
      ) : null}

      <div className="grid gap-5 sm:grid-cols-2">
        <FilterGroup title="Дата отклика">
          <div className="grid w-full grid-cols-2 gap-2">
            <Input
              type="date"
              aria-label="С"
              value={filters.from}
              onChange={(e) => patch({ from: e.target.value })}
            />
            <Input
              type="date"
              aria-label="По"
              value={filters.to}
              onChange={(e) => patch({ to: e.target.value })}
            />
          </div>
        </FilterGroup>
        <FilterGroup title="Зарплата">
          <div className="grid w-full grid-cols-2 gap-2">
            <Input
              type="number"
              min={0}
              placeholder="от"
              value={filters.salaryMin}
              onChange={(e) => patch({ salaryMin: e.target.value })}
            />
            <Input
              type="number"
              min={0}
              placeholder="до"
              value={filters.salaryMax}
              onChange={(e) => patch({ salaryMax: e.target.value })}
            />
          </div>
        </FilterGroup>
      </div>

      <CustomFieldFilters
        fields={fieldsOf(dictionaries, "application")}
        value={filters.cf}
        onChange={(cf) => patch({ cf })}
      />
    </div>
  );
}

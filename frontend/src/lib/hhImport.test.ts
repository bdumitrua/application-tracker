import { describe, expect, it } from "vitest";
import { decodeHhPayload, hhPreview, toHhImportInput } from "./hhImport";

// Shaped like the JSON-LD block of an hh.ru vacancy page
const posting = {
  "@type": "JobPosting",
  title: "Backend Developer",
  hiringOrganization: { "@type": "Organization", name: "Example Group" },
  jobLocation: {
    "@type": "Place",
    address: { addressLocality: "Берлин", addressCountry: "DE" },
  },
  identifier: { name: "Example Group", value: 123456 },
};

const page = {
  url: "https://kazan.hh.ru/vacancy/123456?from=search",
  posting,
  title: null,
  companyName: null,
  employerHref: "/employer/5678?hhtmFrom=vacancy",
  salaryText: null,
  workFormatText: null,
};

describe("toHhImportInput", () => {
  it("reads a vacancy from the JSON-LD block and the employer link", () => {
    expect(toHhImportInput(page)).toEqual({
      vacancy_id: "123456",
      job_title: "Backend Developer",
      company_name: "Example Group",
      employer_id: "5678",
      country: "Германия",
      city: "Берлин",
      work_format: null,
      salary_from: null,
      salary_to: null,
      salary_currency: null,
    });
  });

  it("falls back to the page markup without the JSON-LD block", () => {
    expect(
      toHhImportInput({
        ...page,
        posting: null,
        title: " PHP Developer ",
        companyName: "ООО Ромашка ",
        employerHref: null,
      }),
    ).toMatchObject({
      vacancy_id: "123456",
      job_title: "PHP Developer",
      company_name: "ООО Ромашка",
      employer_id: null,
      country: null,
      city: null,
    });
  });

  it.each([
    [null, { salary_from: null, salary_to: null, salary_currency: null }],
    [
      "от 150 000 до 250 000 ₽ за месяц, на руки",
      { salary_from: 150000, salary_to: 250000, salary_currency: "RUB" },
    ],
    [
      "200 000 – 300 000 ₽ за месяц, до вычета налогов",
      { salary_from: 200000, salary_to: 300000, salary_currency: "RUB" },
    ],
    [
      "от 3 000 $ за месяц",
      { salary_from: 3000, salary_to: null, salary_currency: "USD" },
    ],
    [
      "до 5 000 € за месяц",
      { salary_from: null, salary_to: 5000, salary_currency: "EUR" },
    ],
    [
      "от 500 000 ₸ за месяц",
      { salary_from: null, salary_to: null, salary_currency: null },
    ],
    [
      "Уровень дохода не указан",
      { salary_from: null, salary_to: null, salary_currency: null },
    ],
  ])("reads the salary text %j", (salaryText, salary) => {
    expect(toHhImportInput({ ...page, salaryText })).toMatchObject(salary);
  });

  it("prefers the structured salary over the text", () => {
    const withSalary = {
      ...posting,
      baseSalary: {
        currency: "RUR",
        value: { minValue: 100000, maxValue: 180000, unitText: "MONTH" },
      },
    };
    expect(
      toHhImportInput({ ...page, posting: withSalary, salaryText: "до 1 $" }),
    ).toMatchObject({
      salary_from: 100000,
      salary_to: 180000,
      salary_currency: "RUB",
    });
  });

  it.each([
    [null, null],
    ["Формат работы: удалённо", "remote"],
    ["Формат работы: гибрид", "hybrid"],
    ["Формат работы: на месте работодателя", "office"],
    ["Формат работы: удалённо, гибрид", null],
  ])("reads the work format %j", (workFormatText, workFormat) => {
    expect(toHhImportInput({ ...page, workFormatText })).toMatchObject({
      work_format: workFormat,
    });
  });

  it.each([
    ["not an object", "vacancy"],
    ["no vacancy id", { ...page, url: "https://hh.ru/search", posting: null }],
    ["no title", { ...page, posting: { ...posting, title: " " } }],
    [
      "no company",
      { ...page, posting: { ...posting, hiringOrganization: null } },
    ],
  ])("returns null for %s", (_, raw) => {
    expect(toHhImportInput(raw)).toBeNull();
  });
});

describe("hhPreview", () => {
  const input = {
    vacancy_id: "123456",
    job_title: "PHP Developer",
    company_name: "Acme",
    employer_id: null,
    country: "Германия",
    city: "Берлин",
    work_format: null,
    salary_from: 1000,
    salary_to: null,
    salary_currency: "USD",
  } as const;

  it("APP-12 shows what the button will add", () => {
    expect(hhPreview(input)).toEqual({
      company: "Acme",
      jobTitle: "PHP Developer",
      salary: "от 1\u00a0000 $",
      place: "Берлин, Германия",
      link: "https://hh.ru/vacancy/123456",
    });
  });

  it("APP-12 leaves out what the page does not say, the link stays on hh.ru", () => {
    expect(
      hhPreview({
        ...input,
        vacancy_id: "../@evil.example",
        country: null,
        city: null,
        salary_from: null,
      }),
    ).toMatchObject({
      salary: null,
      place: null,
      link: "https://hh.ru/vacancy/..%2F%40evil.example",
    });
  });
});

describe("decodeHhPayload", () => {
  it.each([
    [
      `#${encodeURIComponent('{"url":"https://hh.ru/vacancy/1"}')}`,
      { url: "https://hh.ru/vacancy/1" },
    ],
    ["", null],
    ["#%E0%A4%A", null],
    ["#not-json", null],
  ])("decodes %j", (hash, expected) => {
    expect(decodeHhPayload(hash)).toEqual(expected);
  });
});

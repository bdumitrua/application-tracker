import { describe, expect, it } from "vitest";
import {
  companySearchParams,
  EMPTY_COMPANY_FILTERS,
  parseCompanyFilters,
} from "./companyFilters";

describe("the country filter in the page URL", () => {
  it.each([[["Корея, Республика"]], [["Корея, Республика", "Сербия"]], [[]]])(
    "survives a reload: %j",
    (country) => {
      const url = companySearchParams(
        { ...EMPTY_COMPANY_FILTERS, country },
        { key: "name", dir: "asc" },
      );
      expect(parseCompanyFilters(new URLSearchParams(url)).country).toEqual(
        country,
      );
    },
  );
});

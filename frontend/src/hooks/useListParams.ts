import { useLocation, useNavigate, useSearchParams } from "react-router";
import type { ListCodec } from "@/lib/filters";

/** Filters and sort of a list, stored in the page URL */
export function useListParams<F, S>(codec: ListCodec<F, S>) {
  const [params] = useSearchParams();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const filters = codec.parseFilters(params);
  const sort = codec.parseSort(params);

  const replace = (nextFilters: F, nextSort: S) => {
    const search = codec.toSearchParams(nextFilters, nextSort);
    navigate({ pathname, search }, { replace: true, preventScrollReset: true });
  };

  return {
    filters,
    sort,
    queryString: params.toString(),
    setFilters: (next: F) => replace(next, sort),
    setSort: (next: S) => replace(filters, next),
  };
}

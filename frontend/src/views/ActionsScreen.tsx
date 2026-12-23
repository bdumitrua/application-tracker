import { lazy, Suspense, useState } from "react";
import { ActionBoard } from "@/components/actions/ActionBoard";
import { ActionsToolbar } from "@/components/actions/ActionsToolbar";
import { ActionsSplit } from "@/components/actions/ActionsSplit";
import { Chip } from "@/components/ui/Chip";
import { StateMessage } from "@/components/ui/StateMessage";
import { useIsWide } from "@/hooks/useIsWide";
import { useNow } from "@/hooks/useNow";
import { useStoredState } from "@/hooks/useStoredState";
import { actionsView, type ActionsView } from "@/lib/actionsLayout";
import {
  matchesFilters,
  NO_ACTION_FILTERS,
  type ActionFilters,
} from "@/lib/actionBoard";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useActions, useCompanyOptions } from "@/lib/queries";

// FullCalendar is large: it loads when a calendar is first shown
const ActionCalendar = lazy(() =>
  import("@/components/actions/ActionCalendar").then((m) => ({
    default: m.ActionCalendar,
  })),
);

const OPEN = ["planned", "in_progress"] as const;

const VIEWS: { view: ActionsView; label: string; isWideOnly: boolean }[] = [
  { view: "board", label: "Доска", isWideOnly: false },
  { view: "calendar", label: "Календарь", isWideOnly: false },
  { view: "split", label: "Доска и календарь", isWideOnly: true },
];

/** Board, calendar, or (desktop only) both side by side, picked by a tab */
export function ActionsScreen() {
  const [filters, setFilters] = useState<ActionFilters>(NO_ACTION_FILTERS);
  const [tab, setTab] = useStoredState("actions-tab", ["board"]);
  const isWide = useIsWide();
  const now = useNow();
  const actions = useActions({ progress: [...OPEN] });
  const companies = useCompanyOptions();
  const view = actionsView(tab[0], isWide);
  const visible = (actions.data ?? []).filter((action) =>
    matchesFilters(
      { type: action.type, companyId: action.company?.id ?? null },
      filters,
    ),
  );

  const error = blockingError(actions);
  const board = error ? (
    <StateMessage
      kind="error"
      text={errorMessage(error)}
      onRetry={() => void actions.refetch()}
    />
  ) : actions.data ? (
    <ActionBoard actions={visible} now={now} />
  ) : (
    <StateMessage kind="loading" />
  );

  const calendar = (
    <Suspense fallback={<StateMessage kind="loading" />}>
      <ActionCalendar filters={filters} isCompact={!isWide} />
    </Suspense>
  );

  return (
    <div className="flex h-[calc(100dvh-4rem)] min-h-0 flex-col md:h-dvh">
      <ActionsToolbar
        filters={filters}
        onFiltersChange={setFilters}
        companies={companies.data?.companies ?? []}
      />
      <div className="flex gap-1.5 px-4 pt-3 md:px-6">
        {VIEWS.filter((item) => isWide || !item.isWideOnly).map((item) => (
          <Chip
            key={item.view}
            isActive={view === item.view}
            onClick={() => setTab([item.view])}
          >
            {item.label}
          </Chip>
        ))}
      </div>
      {view === "split" ? (
        <ActionsSplit board={board} calendar={calendar} />
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          {view === "calendar" ? calendar : board}
        </div>
      )}
    </div>
  );
}

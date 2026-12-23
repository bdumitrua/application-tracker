import type { UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";
import { editorState } from "@/lib/loadState";

/**
 * The gate in front of every editor: the form starts from data that is current
 * (`fresh`) and is never taken away by a refetch. What changes later reaches an
 * open form through `mergeFresh`. The hook lives as long as one record's page:
 * another record needs another instance.
 */
export function useEditorData(
  fresh: UseQueryResult[],
  other: UseQueryResult[] = [],
) {
  const [isOpen, setIsOpen] = useState(false);
  const state = editorState(isOpen, fresh, other);
  if (state.kind === "ready" && !isOpen) setIsOpen(true);

  return {
    error: state.kind === "error" ? state.error : null,
    isReady: state.kind === "ready",
    retry: () => {
      for (const query of [...fresh, ...other]) void query.refetch();
    },
  };
}

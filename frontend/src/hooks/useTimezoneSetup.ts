import { useEffect } from "react";
import { useSaveSettings, useSettings } from "@/lib/queries";

/** Saves the browser's timezone once, while the setting is still empty */
export function useTimezoneSetup(): void {
  const settings = useSettings();
  const { mutate, isPending, isError } = useSaveSettings();
  const isUnset =
    settings.data !== undefined && settings.data.timezone === null;

  useEffect(() => {
    if (!isUnset || isPending || isError) return;
    mutate({ timezone: Intl.DateTimeFormat().resolvedOptions().timeZone });
  }, [isUnset, isPending, isError, mutate]);
}

import { useLocation, useNavigate } from "react-router";
import { settingsTabOf, type SettingsTab } from "@/lib/settingsTabs";

/** The settings tab kept in the location hash, so links like /settings#fields work */
export function useSettingsTab() {
  const { hash } = useLocation();
  const navigate = useNavigate();

  const setTab = (tab: SettingsTab) =>
    navigate({ hash: tab }, { preventScrollReset: true });

  return { tab: settingsTabOf(hash), setTab };
}

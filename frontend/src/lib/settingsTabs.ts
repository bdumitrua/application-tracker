export const SETTINGS_TABS = [
  "notifications",
  "board",
  "fields",
  "import",
  "mailings",
] as const;

export type SettingsTab = (typeof SETTINGS_TABS)[number];

/** Tab ids and the anchors of the sections inside them; old links use the anchors */
const HASH_TABS = new Map<string, SettingsTab>([
  ["notifications", "notifications"],
  ["board", "board"],
  ["statuses", "board"],
  ["sources", "board"],
  ["fields", "fields"],
  ["company-fields", "fields"],
  ["action-fields", "fields"],
  ["import", "import"],
  ["hh-import", "import"],
  ["mailings", "mailings"],
]);

/** The settings tab a location hash opens; unknown hashes open the first one */
export function settingsTabOf(hash: string): SettingsTab {
  const key = hash.startsWith("#") ? hash.slice(1) : hash;
  return HASH_TABS.get(key) ?? "notifications";
}

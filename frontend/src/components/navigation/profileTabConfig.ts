export type ProfileTabId = "personal-style" | "about" | "contact";

export type ProfileTabDefinition = {
  id: ProfileTabId;
  label: string;
  order: number;
  enabled: boolean;
};

const DEFAULT_PROFILE_TABS: ProfileTabDefinition[] = [
  { id: "personal-style", label: "Personal Style", order: 0, enabled: true },
];

export function getDefaultProfileTabs(): ProfileTabDefinition[] {
  return [...DEFAULT_PROFILE_TABS];
}

export function normalizeTabs(tabs: ProfileTabDefinition[]): ProfileTabDefinition[] {
  return [...tabs].sort((a, b) => a.order - b.order);
}

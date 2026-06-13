import { getDefaultProfileTabs, normalizeTabs, type ProfileTabDefinition, type ProfileTabId } from "./profileTabConfig";

export type ProfileTab = ProfileTabId;

export function getEnabledTabs(tabs: ProfileTabDefinition[] = getDefaultProfileTabs()): ProfileTabDefinition[] {
  return normalizeTabs(tabs).filter((tab) => tab.enabled);
}

export function resolveActiveTab(tabs: ProfileTabDefinition[], requested: ProfileTabId): ProfileTabId {
  const enabled = getEnabledTabs(tabs);
  if (enabled.some((tab) => tab.id === requested)) {
    return requested;
  }
  return enabled[0]?.id ?? "personal-style";
}

export function nextTab(current: ProfileTab, direction: "forward" | "back"): ProfileTab {
  const tabs = getEnabledTabs([
    { id: "about", label: "About", order: 0, enabled: true },
    { id: "personal-style", label: "Personal Style", order: 1, enabled: true },
    { id: "contact", label: "Contact", order: 2, enabled: true },
  ]).map((tab) => tab.id);
  const index = tabs.indexOf(current);
  if (direction === "forward") {
    return tabs[Math.min(index + 1, tabs.length - 1)];
  }
  return tabs[Math.max(index - 1, 0)];
}

import { getEnabledTabs } from "./ProfileTabs";
import type { ProfileTabDefinition, ProfileTabId } from "./profileTabConfig";
import type { NavigationVariant } from "../../features/personal-style/public/pageViewModel";

export type NavigationRenderInput = {
  tabs: ProfileTabDefinition[];
  activeTabId: ProfileTabId;
  variant: NavigationVariant;
};

export function renderNavigation(input: NavigationRenderInput): string {
  const tabs = getEnabledTabs(input.tabs);
  const tabSummary = tabs
    .map((tab) => `${tab.id}${tab.id === input.activeTabId ? "(active)" : ""}`)
    .join("|");
  const landmark = input.variant === "desktop-left-rail" ? "left-rail" : "top-entry";
  return `nav:${landmark}:${tabSummary}`;
}

export function getA11yAttributes(input: NavigationRenderInput): Record<string, string> {
  return {
    role: "navigation",
    "aria-label": "Profile navigation",
    "data-variant": input.variant,
    "data-active-tab": input.activeTabId,
  };
}

export function getKeyboardNextTab(
  tabs: ProfileTabDefinition[],
  activeTabId: ProfileTabId,
  key: "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown"
): ProfileTabId {
  const enabled = getEnabledTabs(tabs).map((tab) => tab.id);
  const index = enabled.indexOf(activeTabId);
  if (index < 0 || enabled.length === 0) {
    return "personal-style";
  }

  const isBackward = key === "ArrowLeft" || key === "ArrowUp";
  const nextIndex = isBackward ? Math.max(index - 1, 0) : Math.min(index + 1, enabled.length - 1);
  return enabled[nextIndex];
}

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

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export function renderNavigationHtml(input: NavigationRenderInput): string {
  const tabs = getEnabledTabs(input.tabs);
  const attrs = getA11yAttributes(input);
  const navClass =
    input.variant === "desktop-left-rail"
      ? "personal-style__nav"
      : "personal-style__nav personal-style__nav--top-entry";

  const tabHtml = tabs
    .map((tab) => {
      const isActive = tab.id === input.activeTabId;
      const className = isActive ? "personal-style__tab personal-style__tab--active" : "personal-style__tab";
      return `<a href="#" class="${className}" role="tab" aria-selected="${String(
        isActive
      )}" data-tab-id="${escapeHtml(tab.id)}">${escapeHtml(tab.label)}</a>`;
    })
    .join("");

  return `<nav class="${navClass}" role="${attrs.role}" aria-label="${attrs["aria-label"]}" data-variant="${attrs["data-variant"]}" data-active-tab="${attrs["data-active-tab"]}">${tabHtml}</nav>`;
}

export function getA11yAttributes(input: NavigationRenderInput): Record<string, string> {
  return {
    role: "navigation",
    "aria-label": "拾光导航",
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

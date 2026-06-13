import { getDefaultProfileTabs, type ProfileTabDefinition, type ProfileTabId } from "../../../components/navigation/profileTabConfig";

export type ViewerRole = "visitor" | "owner";
export type NavigationVariant = "desktop-left-rail" | "small-screen-top-entry";
export type ContentKind = "ready" | "empty" | "error";

export type PublishedMaterialSummary = {
  id: string;
  materialType: "photo" | "video" | "text";
  title: string;
  description?: string;
  displayOrder: number;
};

export type PersonalStyleContentState = {
  kind: ContentKind;
  message?: string;
  items?: PublishedMaterialSummary[];
  ownerAction: "go-create-personal-style" | "none";
};

export type PersonalStylePageViewModel = {
  siteId: string;
  viewerRole: ViewerRole;
  activeTabId: ProfileTabId;
  navigationVariant: NavigationVariant;
  tabs: ProfileTabDefinition[];
  contentState: PersonalStyleContentState;
  showOwnerCta: boolean;
};

export function resolveNavigationVariant(viewportWidth: number): NavigationVariant {
  return viewportWidth < 768 ? "small-screen-top-entry" : "desktop-left-rail";
}

export function createPageViewModel(input: {
  siteId: string;
  viewerRole: ViewerRole;
  viewportWidth?: number;
  activeTabId?: ProfileTabId;
  tabs?: ProfileTabDefinition[];
  contentState: PersonalStyleContentState;
}): PersonalStylePageViewModel {
  const tabs = input.tabs ?? getDefaultProfileTabs();
  const activeTabId = input.activeTabId ?? "personal-style";
  const navigationVariant = resolveNavigationVariant(input.viewportWidth ?? 1280);
  const showOwnerCta = input.viewerRole === "owner" && input.contentState.kind === "empty";

  return {
    siteId: input.siteId,
    viewerRole: input.viewerRole,
    activeTabId,
    navigationVariant,
    tabs,
    contentState: input.contentState,
    showOwnerCta,
  };
}

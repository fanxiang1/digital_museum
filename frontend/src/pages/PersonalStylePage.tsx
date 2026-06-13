import { renderNavigation } from "../components/navigation/ProfileNavigation";
import { getDefaultProfileTabs } from "../components/navigation/profileTabConfig";
import { useOwnerGuard } from "../features/personal-style/auth/useOwnerGuard";
import { renderNoDataState } from "../features/personal-style/public/NoDataStatePanel";
import { createPageViewModel } from "../features/personal-style/public/pageViewModel";
import { fetchPublishedMaterials, toPublicListState } from "../features/personal-style/public/usePublishedMaterials";

type PersonalStylePageOptions = {
  siteId?: string;
  currentToken?: string;
  viewportWidth?: number;
};

export async function PersonalStylePage(options: PersonalStylePageOptions = {}): Promise<string> {
  const siteId = options.siteId ?? "site-default";
  const ownerGuard = useOwnerGuard(options.currentToken);
  const items = await fetchPublishedMaterials(siteId).catch(() => []);
  const contentState = toPublicListState(items, ownerGuard.isOwner ? "owner" : "visitor");
  const viewModel = createPageViewModel({
    siteId,
    viewerRole: ownerGuard.isOwner ? "owner" : "visitor",
    viewportWidth: options.viewportWidth,
    tabs: getDefaultProfileTabs(),
    contentState,
  });

  const nav = renderNavigation({
    tabs: viewModel.tabs,
    activeTabId: viewModel.activeTabId,
    variant: viewModel.navigationVariant,
  });

  if (viewModel.contentState.kind === "empty") {
    const panel = renderNoDataState({
      message: viewModel.contentState.message ?? "No published materials yet.",
      showOwnerCta: viewModel.showOwnerCta,
    });
    return `Personal Style Page|${nav}|${panel}`;
  }

  return `Personal Style Page|${nav}|ready:${items.length}`;
}

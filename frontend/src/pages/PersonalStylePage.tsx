import { renderNavigation } from "../components/navigation/ProfileNavigation";
import { getDefaultProfileTabs } from "../components/navigation/profileTabConfig";
import { useOwnerGuard } from "../features/personal-style/auth/useOwnerGuard";
import { renderNoDataState, renderNoDataStateHtml } from "../features/personal-style/public/NoDataStatePanel";
import { createPageViewModel } from "../features/personal-style/public/pageViewModel";
import { fetchPublishedMaterials, toPublicListState, type PublishedMaterial } from "../features/personal-style/public/usePublishedMaterials";

type PersonalStylePageOptions = {
  siteId?: string;
  currentToken?: string;
  viewportWidth?: number;
};

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function formatMaterialTypeLabel(materialType: string): string {
  if (materialType === "photo") {
    return "影像志";
  }
  if (materialType === "video") {
    return "映像篇";
  }
  return "文叙录";
}

function formatDate(iso?: string): string {
  if (!iso) {
    return "时间待定";
  }
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return "时间待定";
  }
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  const hh = String(date.getHours()).padStart(2, "0");
  const mm = String(date.getMinutes()).padStart(2, "0");
  const ss = String(date.getSeconds()).padStart(2, "0");
  return `${y}-${m}-${d} ${hh}:${mm}:${ss}`;
}

function renderSubNavigation(items: { materialType: string }[]): string {
  const photoCount = items.filter((item) => item.materialType === "photo").length;
  const videoCount = items.filter((item) => item.materialType === "video").length;
  const textCount = items.filter((item) => item.materialType === "text").length;

  return `<div class="personal-style__subnav personal-style__subnav--collapsed" aria-hidden="true"><button type="button" class="personal-style__subnav-item" data-filter="photo"><span>图像志</span><strong>${photoCount}</strong></button><button type="button" class="personal-style__subnav-item" data-filter="video"><span>影像馆</span><strong>${videoCount}</strong></button><button type="button" class="personal-style__subnav-item" data-filter="text"><span>文叙录</span><strong>${textCount}</strong></button></div>`;
}

function renderSidebar(items: { materialType: string }[]): string {
  const totalCount = items.length;
  return `<aside class="personal-style__sidebar"><div class="personal-style__brand-card"><p class="personal-style__eyebrow">创作者札记</p><h2>拾光馆</h2><p>沉淀审美灵感、创作方法与作品背后的叙事脉络。</p></div><nav class="personal-style__navframe" role="navigation" aria-label="拾光导航"><button type="button" class="personal-style__nav-main" data-tab-id="personal-style" aria-expanded="false"><span class="personal-style__nav-main-left"><span class="personal-style__nav-arrow" aria-hidden="true">▸</span><span class="personal-style__nav-main-label">拾光</span></span><span class="personal-style__nav-main-right"><strong class="personal-style__nav-total">${totalCount}</strong></span></button>${renderSubNavigation(
    items
  )}</nav></aside>`;
}

function renderSearchPanel(): string {
  return `<section class="personal-style__summary"><div class="personal-style__summary-head"><div class="personal-style__summary-topline"><p id="ps-filter-hint" class="personal-style__summary-hint">当前按近半年内容展示</p><p id="ps-result-count" class="personal-style__summary-count">0 条结果</p></div><div class="personal-style__summary-search"><label class="personal-style__summary-control personal-style__summary-control--keyword"><input id="ps-search-keyword" type="search" placeholder="搜索标题或摘要关键词" aria-label="关键词搜索" /></label><label class="personal-style__summary-control"><input id="ps-date-from" type="date" aria-label="发布时间起始日期" /></label><label class="personal-style__summary-control"><input id="ps-date-to" type="date" aria-label="发布时间结束日期" /></label><label class="personal-style__summary-control"><select id="ps-sort-by" aria-label="排序方式"><option value="published-desc">发布时间：最新优先</option><option value="published-asc">发布时间：最早优先</option><option value="name-asc">名称：A-Z</option></select></label><button id="ps-reset-filters" type="button" class="personal-style__summary-reset">重置筛选</button></div></div></section>`;
}

function renderReadyCards(items: PublishedMaterial[]): string {
  const typedItems = items;
  const firstItem = typedItems[0];
  const cards = items
    .map((item, index) => {
      const description = item.description
        ? `<p class="personal-style__card-description">${escapeHtml(item.description)}</p>`
        : `<p class="personal-style__card-description">此条目暂无摘要，进入详情页可查看完整叙述与多媒体内容。</p>`;
      return `<article class="personal-style__card" data-item-id="${escapeHtml((item as PublishedMaterial).id)}" data-material-type="${escapeHtml(
        item.materialType
      )}"><div class="personal-style__card-media" aria-hidden="true"></div><div class="personal-style__card-body"><p class="personal-style__card-type">${escapeHtml(
        formatMaterialTypeLabel(item.materialType)
      )}</p><h3>${escapeHtml(item.title)}</h3>${description}<p class="personal-style__card-meta"><span class="personal-style__card-rank">第 ${
        index + 1
      } 则</span><span class="personal-style__card-time">发布：${escapeHtml(
        formatDate(item.publishedAt)
      )}</span><span class="personal-style__card-time">更新：${escapeHtml(
        formatDate(item.updatedAt)
      )}</span></p></div></article>`;
    })
    .join("");
  const itemsJson = JSON.stringify(typedItems).replace(/</g, "\\u003c");
  const initialTitle = firstItem ? escapeHtml(firstItem.title) : "请选择内容";
  const initialType = firstItem ? formatMaterialTypeLabel(firstItem.materialType) : "-";
  const initialDesc = firstItem?.description ? escapeHtml(firstItem.description) : "点击任意卡片查看对应详情预览。";
  const initialTime = firstItem
    ? `发布：${escapeHtml(formatDate(firstItem.publishedAt))}<br>更新：${escapeHtml(formatDate(firstItem.updatedAt))}`
    : "发布：时间待定<br>更新：时间待定";

  return `<section class="personal-style__content"><div class="personal-style__detail" data-active-item-id="${escapeHtml(
    firstItem?.id ?? ""
  )}"><div class="personal-style__detail-head"><p id="personal-style-detail-type" class="personal-style__card-type">${escapeHtml(
    initialType
  )}</p><h3 id="personal-style-detail-title">${initialTitle}</h3><p id="personal-style-detail-desc" class="personal-style__card-description">${initialDesc}</p><p id="personal-style-detail-time" class="personal-style__detail-time">${initialTime}</p></div><div id="personal-style-detail-media" class="personal-style__detail-media"></div><div id="personal-style-detail-text" class="personal-style__detail-text"></div></div><div class="personal-style__grid">${cards}</div><script type="application/json" id="personal-style-items-data">${itemsJson}</script></section>`;
}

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
    const panelState = renderNoDataState({
      message: viewModel.contentState.message ?? "当前尚未发布任何个人风采内容。",
      showOwnerCta: viewModel.showOwnerCta,
    });
    const panelHtml = renderNoDataStateHtml({
      message: viewModel.contentState.message ?? "当前尚未发布任何个人风采内容。",
      showOwnerCta: viewModel.showOwnerCta,
    });
    return `<main class="personal-style"><!-- Personal Style Page | ${nav}|${panelState} --><div class="personal-style__layout">${renderSidebar(
      []
    )}<section class="personal-style__main">${renderSearchPanel()}${panelHtml}</section></div></main>`;
  }

  const cards = renderReadyCards(items);
  return `<main class="personal-style"><!-- Personal Style Page | ${nav}|ready:${items.length} --><div class="personal-style__layout">${renderSidebar(
    items
  )}<section class="personal-style__main">${renderSearchPanel()}${cards}</section></div></main>`;
}

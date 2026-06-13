import { PersonalStylePage } from "./pages/PersonalStylePage";
import { renderLoginPage } from "./features/auth/LoginPage";
import { renderRegisterPage } from "./features/auth/RegisterPage";
import { initLoginPage, initRegisterPage } from "./features/auth/initAuthPage";
import "./styles/theme.css";
import "./features/personal-style/public/personalStyle.css";
import "./features/auth/auth.css";

type PreviewItem = {
  id: string;
  materialType: "photo" | "video" | "text";
  title: string;
  description?: string;
  previewUrl?: string;
  textBody?: string;
  publishedAt?: string;
  updatedAt?: string;
};

function resolvePreviewSource(item: PreviewItem): string {
  if (item.previewUrl && /^https?:\/\//.test(item.previewUrl)) {
    return item.previewUrl;
  }
  if (item.materialType === "photo") {
    return `https://picsum.photos/seed/${encodeURIComponent(item.id)}/1200/720`;
  }
  if (item.materialType === "video") {
    return "https://interactive-examples.mdn.mozilla.net/media/cc0-videos/flower.mp4";
  }
  return "";
}

function materialTypeLabel(materialType: PreviewItem["materialType"]): string {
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

function parsePreviewItems(raw: string): PreviewItem[] | null {
  try {
    return JSON.parse(raw) as PreviewItem[];
  } catch {
    return null;
  }
}

function setupPersonalStyleDetails(root: HTMLElement) {
  const dataNode = root.querySelector<HTMLScriptElement>("#personal-style-items-data");
  if (!dataNode?.textContent) {
    return {
      renderById: () => {},
      renderFirstVisible: () => {},
    };
  }

  const items = parsePreviewItems(dataNode.textContent);
  if (!items) {
    return {
      renderById: () => {},
      renderFirstVisible: () => {},
    };
  }

  if (items.length === 0) {
    return {
      renderById: () => {},
      renderFirstVisible: () => {},
    };
  }

  const detailType = root.querySelector<HTMLElement>("#personal-style-detail-type");
  const detailTitle = root.querySelector<HTMLElement>("#personal-style-detail-title");
  const detailDesc = root.querySelector<HTMLElement>("#personal-style-detail-desc");
  const detailTime = root.querySelector<HTMLElement>("#personal-style-detail-time");
  const detailMedia = root.querySelector<HTMLElement>("#personal-style-detail-media");
  const detailText = root.querySelector<HTMLElement>("#personal-style-detail-text");

  const getCards = () => Array.from(root.querySelectorAll<HTMLElement>(".personal-style__card[data-item-id]"));
  const itemById = new Map(items.map((item) => [item.id, item]));

  const setActiveCard = (id: string) => {
    getCards().forEach((card) => {
      card.classList.toggle("personal-style__card--active", card.dataset.itemId === id);
    });
  };

  const renderItem = (item: PreviewItem) => {
    if (!detailType || !detailTitle || !detailDesc || !detailTime || !detailMedia || !detailText) {
      return;
    }
    detailType.textContent = materialTypeLabel(item.materialType);
    detailTitle.textContent = item.title;
    detailDesc.textContent = item.description || "该内容暂无摘要说明。";
    detailTime.innerHTML = `发布：${formatDate(item.publishedAt)}<br>更新：${formatDate(item.updatedAt)}`;

    const src = resolvePreviewSource(item);
    if (item.materialType === "photo") {
      detailMedia.innerHTML = src
        ? `<img src="${src}" alt="${item.title}" loading="lazy" />`
        : `<div class="personal-style__detail-empty">该图片暂不可预览</div>`;
      detailText.textContent = "";
    } else if (item.materialType === "video") {
      detailMedia.innerHTML = src
        ? `<video controls preload="metadata" src="${src}"></video>`
        : `<div class="personal-style__detail-empty">该视频暂不可预览</div>`;
      detailText.textContent = "";
    } else {
      detailMedia.innerHTML = "";
      const body = item.textBody?.trim() || item.description || "该文章暂无正文内容。";
      const excerpt = body.length > 360 ? `${body.slice(0, 360)}...` : body;
      detailText.textContent = excerpt;
    }
    setActiveCard(item.id);
  };

  getCards().forEach((card) => {
    card.addEventListener("click", () => {
      const itemId = card.dataset.itemId;
      if (!itemId) {
        return;
      }
      const item = itemById.get(itemId);
      if (!item) {
        return;
      }
      renderItem(item);
    });
  });

  const renderById = (id: string | null) => {
    if (!id) {
      return;
    }
    const item = itemById.get(id);
    if (item) {
      renderItem(item);
    }
  };

  const renderFirstVisible = () => {
    const firstVisibleCard = getCards().find((card) => !card.classList.contains("personal-style__card--hidden"));
    const id = firstVisibleCard?.dataset.itemId ?? null;
    renderById(id);
  };

  renderById(items[0]?.id ?? null);

  return {
    renderById,
    renderFirstVisible,
  };
}

function setupPersonalStyleFilters(root: HTMLElement) {
  const dataNode = root.querySelector<HTMLScriptElement>("#personal-style-items-data");
  const filterItems = root.querySelectorAll<HTMLElement>(".personal-style__subnav-item[data-filter]");
  const cards = root.querySelectorAll<HTMLElement>(".personal-style__card[data-material-type]");
  const cardGrid = root.querySelector<HTMLElement>(".personal-style__grid");
  if (filterItems.length === 0 || cards.length === 0 || !cardGrid || !dataNode?.textContent) {
    return;
  }
  const items = parsePreviewItems(dataNode.textContent);
  if (!items) {
    return;
  }
  const itemById = new Map(items.map((item) => [item.id, item]));
  const keywordInput = root.querySelector<HTMLInputElement>("#ps-search-keyword");
  const dateFromInput = root.querySelector<HTMLInputElement>("#ps-date-from");
  const dateToInput = root.querySelector<HTMLInputElement>("#ps-date-to");
  const sortSelect = root.querySelector<HTMLSelectElement>("#ps-sort-by");
  const resetButton = root.querySelector<HTMLButtonElement>("#ps-reset-filters");
  const resultCount = root.querySelector<HTMLElement>("#ps-result-count");
  const filterHint = root.querySelector<HTMLElement>("#ps-filter-hint");

  const detail = setupPersonalStyleDetails(root);
  const subnav = root.querySelector<HTMLElement>(".personal-style__subnav");
  const primaryTab = root.querySelector<HTMLElement>(".personal-style__nav-main[data-tab-id='personal-style']");
  const navArrow = root.querySelector<HTMLElement>(".personal-style__nav-arrow");
  let typeFilter = "all";

  const setSubnavExpanded = (expanded: boolean) => {
    if (!subnav) {
      return;
    }
    subnav.classList.toggle("personal-style__subnav--collapsed", !expanded);
    subnav.setAttribute("aria-hidden", String(!expanded));
    primaryTab?.setAttribute("aria-expanded", String(expanded));
    primaryTab?.classList.toggle("personal-style__nav-main--expanded", expanded);
    navArrow?.classList.toggle("personal-style__nav-arrow--expanded", expanded);
  };

  primaryTab?.addEventListener("click", (event) => {
    event.preventDefault();
    const expanded = subnav ? subnav.classList.contains("personal-style__subnav--collapsed") : false;
    setSubnavExpanded(expanded);
  });

  const getPublishedTs = (item?: PreviewItem): number => {
    if (!item?.publishedAt) {
      return 0;
    }
    const ts = new Date(item.publishedAt).getTime();
    return Number.isNaN(ts) ? 0 : ts;
  };

  const getKeyword = (): string => (keywordInput?.value ?? "").trim().toLowerCase();
  const getDateFrom = (): string => (dateFromInput?.value ?? "").trim();
  const getDateTo = (): string => (dateToInput?.value ?? "").trim();
  const getSort = (): string => sortSelect?.value ?? "published-desc";
  const toISODate = (date: Date): string => {
    const y = date.getFullYear();
    const m = String(date.getMonth() + 1).padStart(2, "0");
    const d = String(date.getDate()).padStart(2, "0");
    return `${y}-${m}-${d}`;
  };

  const initializeDefaultDateRange = () => {
    if (!dateFromInput || !dateToInput) {
      return;
    }
    if (!dateFromInput.value && !dateToInput.value) {
      const today = new Date();
      const sixMonthsAgo = new Date(today);
      sixMonthsAgo.setMonth(sixMonthsAgo.getMonth() - 6);
      dateFromInput.value = toISODate(sixMonthsAgo);
      dateToInput.value = toISODate(today);
    }
  };

  const matchesSearch = (item: PreviewItem): boolean => {
    const keyword = getKeyword();
    const from = getDateFrom();
    const to = getDateTo();
    const haystack = `${item.title} ${item.description ?? ""}`.toLowerCase();
    if (keyword && !haystack.includes(keyword)) {
      return false;
    }
    const published = item.publishedAt ? item.publishedAt.slice(0, 10) : "";
    const updated = item.updatedAt ? item.updatedAt.slice(0, 10) : "";
    const inRange = (dateText: string): boolean => {
      if (!dateText) {
        return false;
      }
      if (from && dateText < from) {
        return false;
      }
      if (to && dateText > to) {
        return false;
      }
      return true;
    };
    if ((from || to) && !inRange(published) && !inRange(updated)) {
      return false;
    }
    return true;
  };

  const reorderCards = () => {
    const orderedCards = Array.from(cards).sort((a, b) => {
      const aItem = itemById.get(a.dataset.itemId ?? "");
      const bItem = itemById.get(b.dataset.itemId ?? "");
      const sortMode = getSort();
      if (sortMode === "name-asc") {
        const aName = aItem?.title ?? "";
        const bName = bItem?.title ?? "";
        return aName.localeCompare(bName, "zh-Hans-CN");
      }
      const aTs = getPublishedTs(aItem);
      const bTs = getPublishedTs(bItem);
      if (sortMode === "published-asc") {
        return aTs - bTs;
      }
      return bTs - aTs;
    });
    orderedCards.forEach((card) => cardGrid.appendChild(card));
  };

  const applyFilter = () => {
    reorderCards();
    filterItems.forEach((item) => {
      item.classList.toggle("personal-style__subnav-item--active", item.dataset.filter === typeFilter);
    });

    let visibleCount = 0;
    const orderedCards = Array.from(cardGrid.querySelectorAll<HTMLElement>(".personal-style__card[data-material-type]"));
    orderedCards.forEach((card) => {
      const cardType = card.dataset.materialType;
      const item = itemById.get(card.dataset.itemId ?? "");
      const byType = typeFilter === "all" || cardType === typeFilter;
      const bySearch = item ? matchesSearch(item) : false;
      const visible = byType && bySearch;
      card.classList.toggle("personal-style__card--hidden", !visible);
      const rankNode = card.querySelector<HTMLElement>(".personal-style__card-rank");
      if (visible) {
        visibleCount += 1;
        if (rankNode) {
          rankNode.textContent = `第 ${visibleCount} 则`;
        }
      } else if (rankNode) {
        rankNode.textContent = "";
      }
    });

    if (resultCount) {
      resultCount.textContent = `${visibleCount} 条结果`;
    }
    if (filterHint) {
      const typeLabel =
        typeFilter === "photo" ? "图像志" : typeFilter === "video" ? "影像馆" : typeFilter === "text" ? "文叙录" : "全部";
      const keyword = getKeyword();
      const keywordText = keyword ? `，关键词“${keyword}”` : "";
      filterHint.textContent = `筛选：${typeLabel}${keywordText}`;
    }
    detail.renderFirstVisible();
  };

  filterItems.forEach((item) => {
    item.addEventListener("click", () => {
      const nextFilter = item.dataset.filter ?? "all";
      typeFilter = typeFilter === nextFilter ? "all" : nextFilter;
      setSubnavExpanded(true);
      applyFilter();
    });
  });

  keywordInput?.addEventListener("input", applyFilter);
  dateFromInput?.addEventListener("change", applyFilter);
  dateToInput?.addEventListener("change", applyFilter);
  sortSelect?.addEventListener("change", applyFilter);
  resetButton?.addEventListener("click", () => {
    if (keywordInput) {
      keywordInput.value = "";
    }
    if (sortSelect) {
      sortSelect.value = "published-desc";
    }
    if (dateFromInput && dateToInput) {
      const today = new Date();
      const sixMonthsAgo = new Date(today);
      sixMonthsAgo.setMonth(sixMonthsAgo.getMonth() - 6);
      const y1 = sixMonthsAgo.getFullYear();
      const m1 = String(sixMonthsAgo.getMonth() + 1).padStart(2, "0");
      const d1 = String(sixMonthsAgo.getDate()).padStart(2, "0");
      const y2 = today.getFullYear();
      const m2 = String(today.getMonth() + 1).padStart(2, "0");
      const d2 = String(today.getDate()).padStart(2, "0");
      dateFromInput.value = `${y1}-${m1}-${d1}`;
      dateToInput.value = `${y2}-${m2}-${d2}`;
    }
    typeFilter = "all";
    applyFilter();
  });

  initializeDefaultDateRange();
  applyFilter();
}

export async function AppRoot() {
  const app = document.getElementById("app");
  if (!app) {
    return;
  }

  const route = window.location.hash.replace("#", "");
  let content: string;
  if (route === "register") {
    content = renderRegisterPage();
  } else if (route === "login") {
    content = renderLoginPage({ activeMethod: "password" });
  } else {
    content = await PersonalStylePage();
  }
  app.innerHTML = content;
  if (route === "register") {
    initRegisterPage(app);
  } else if (route === "login") {
    initLoginPage(app);
  } else {
    setupPersonalStyleFilters(app);
  }
}

void AppRoot();
window.addEventListener("hashchange", () => {
  void AppRoot();
});

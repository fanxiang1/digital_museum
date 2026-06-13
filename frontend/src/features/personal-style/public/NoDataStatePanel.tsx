export function renderNoDataState(options: {
  message: string;
  showOwnerCta: boolean;
  ownerActionLabel?: string;
}): string {
  const action = options.showOwnerCta ? options.ownerActionLabel ?? "go-create-personal-style" : "none";
  return `empty:${options.message}:action=${action}`;
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export function renderNoDataStateHtml(options: {
  message: string;
  showOwnerCta: boolean;
  ownerActionLabel?: string;
}): string {
  const ownerLabel = options.ownerActionLabel ?? "发布首篇拾光";
  const ownerCta = options.showOwnerCta
    ? `<a href="#" class="personal-style__owner-cta" aria-label="${escapeHtml(ownerLabel)}">${escapeHtml(
        ownerLabel
      )}</a>`
    : "";
  return `<section class="personal-style__empty"><p class="personal-style__eyebrow">内容待启</p><h2>你的展示页已经就绪</h2><p>${escapeHtml(
    options.message
  )}</p>${ownerCta}</section>`;
}

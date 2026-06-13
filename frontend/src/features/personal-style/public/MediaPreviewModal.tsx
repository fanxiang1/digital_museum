import type { PublishedMaterial } from "./usePublishedMaterials";

export function renderPreview(material: PublishedMaterial | null): string {
  if (!material) return "preview:closed";
  if (material.materialType === "photo") return `photo:${material.title}`;
  if (material.materialType === "video") return `video:${material.title}`;
  return `text:${material.title}`;
}

export function fallbackPreviewMessage(): string {
  return "Content preview unavailable. Please try again.";
}

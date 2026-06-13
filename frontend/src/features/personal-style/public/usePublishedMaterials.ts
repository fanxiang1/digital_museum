import { apiRequest } from "../../../services/apiClient";
import type { PersonalStyleContentState, ViewerRole } from "./pageViewModel";

export type PublishedMaterial = {
  id: string;
  materialType: "photo" | "video" | "text";
  title: string;
  description?: string;
  displayOrder: number;
  previewUrl?: string;
  textBody?: string;
  publishedAt?: string;
  updatedAt?: string;
};

export async function fetchPublishedMaterials(siteId: string): Promise<PublishedMaterial[]> {
  const data = await apiRequest<{ items: PublishedMaterial[] }>(`/api/public/showcase?siteId=${siteId}`);
  return data.items;
}

export function toPublicListState(items: PublishedMaterial[], viewerRole: ViewerRole = "visitor"): PersonalStyleContentState {
  if (items.length === 0) {
    return {
      kind: "empty",
      message: "当前尚未发布任何个人风采内容。",
      ownerAction: viewerRole === "owner" ? "go-create-personal-style" : "none",
    };
  }
  return {
    kind: "ready",
    items,
    ownerAction: "none",
  };
}

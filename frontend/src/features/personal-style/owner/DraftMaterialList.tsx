import { apiRequest } from "../../../services/apiClient";

export async function publishMaterial(materialId: string, token: string) {
  return apiRequest(`/api/owner/showcase/${materialId}/publish`, {
    method: "POST",
    token,
  });
}

export function renderDraftListTitles(items: Array<{ title: string; status: string }>): string[] {
  return items.filter((item) => item.status === "draft").map((item) => item.title);
}

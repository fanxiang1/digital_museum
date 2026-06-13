import { apiRequest } from "../../../services/apiClient";

export async function deleteMaterial(materialId: string, token: string) {
  return apiRequest(`/api/owner/showcase/${materialId}`, {
    method: "DELETE",
    token,
  });
}

export async function unpublishMaterial(materialId: string, token: string) {
  return apiRequest(`/api/owner/showcase/${materialId}/unpublish`, {
    method: "POST",
    token,
  });
}

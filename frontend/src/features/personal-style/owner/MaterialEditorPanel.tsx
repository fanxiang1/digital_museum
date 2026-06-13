import { apiRequest } from "../../../services/apiClient";

export async function updateMaterial(
  materialId: string,
  payload: { title?: string; description?: string; textBody?: string; displayOrder?: number },
  token: string
) {
  return apiRequest(`/api/owner/showcase/${materialId}`, {
    method: "PATCH",
    body: payload,
    token,
  });
}

import { apiRequest } from "../../../services/apiClient";

export type UploadPayload = {
  siteId: string;
  materialType: "photo" | "video" | "text";
  title: string;
  description?: string;
  textBody?: string;
  mediaAssetId?: string;
};

export async function uploadDraftMaterial(payload: UploadPayload, token: string) {
  return apiRequest("/api/owner/showcase", {
    method: "POST",
    body: payload,
    token,
  });
}

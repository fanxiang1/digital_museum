type RequestOptions = {
  method?: string;
  body?: unknown;
  token?: string;
};

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    method: options.method ?? "GET",
    headers: {
      "Content-Type": "application/json",
      ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
    },
    body: options.body ? JSON.stringify(options.body) : undefined,
  });

  if (!response.ok) {
    let errorMessage = `api error: ${response.status}`;
    try {
      const payload = (await response.json()) as { code?: string; message?: string };
      if (payload.message) {
        errorMessage = payload.message;
      } else if (payload.code) {
        errorMessage = payload.code;
      }
    } catch {
      // keep fallback message
    }
    throw new Error(errorMessage);
  }
  return (await response.json()) as T;
}

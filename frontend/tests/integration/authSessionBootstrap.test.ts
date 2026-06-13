import { beforeEach, describe, expect, test, vi } from "vitest";
import { useAuthSession } from "../../src/features/auth/useAuthSession";

describe("auth session bootstrap", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  test("returns authenticated session payload", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ authenticated: true, accountId: "a-1", username: "museum-user" }),
      })
    );

    const session = await useAuthSession("token-1");
    expect(session.authenticated).toBe(true);
    expect(session.accountId).toBe("a-1");
  });
});


import { beforeEach, describe, expect, test, vi } from "vitest";
import { createRegistrationAction } from "../../src/features/auth/registerActions";

describe("registration flow", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  test("requests code then registers", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValueOnce({
          ok: true,
          json: async () => ({ challengeId: "ch-1", expiresInSeconds: 300, resendCooldownSeconds: 60, debugCode: "123456" }),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: async () => ({ accountId: "a-1", username: "museum-user", session: "token-1", redirectTo: "/" }),
        })
    );

    const action = createRegistrationAction();
    const challenge = await action.requestCode("email", "new@example.com");
    const result = await action.submit({
      channel: "email",
      contactValue: "new@example.com",
      username: "museum-user",
      password: "strong-pass-123",
      verificationCode: challenge.debugCode ?? "123456",
      challengeId: challenge.challengeId,
    });

    expect(result.accountId).toBe("a-1");
    expect(result.redirectTo).toBe("/");
  });
});


import { PersonalStylePage } from "../../src/pages/PersonalStylePage";
import { describe, expect, test } from "vitest";

describe("owner empty CTA", () => {
  test("shows create CTA for owner only", async () => {
    const ownerOutput = await PersonalStylePage({
      siteId: "empty-site",
      currentToken: "local-owner-token",
      viewportWidth: 1280,
    });
    const visitorOutput = await PersonalStylePage({
      siteId: "empty-site",
      currentToken: "not-owner",
      viewportWidth: 1280,
    });

    expect(ownerOutput).toContain("action=go-create-personal-style");
    expect(visitorOutput).toContain("action=none");
  });
});

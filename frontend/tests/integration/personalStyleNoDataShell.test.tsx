import { PersonalStylePage } from "../../src/pages/PersonalStylePage";
import { describe, expect, test } from "vitest";

describe("personal style no-data shell", () => {
  test("renders navigation and empty state for visitor", async () => {
    const output = await PersonalStylePage({ siteId: "empty-site", viewportWidth: 1280 });
    expect(output).toContain("Personal Style Page");
    expect(output).toContain("nav:left-rail:personal-style(active)");
    expect(output).toContain("empty:当前尚未发布任何个人风采内容。");
    expect(output).toContain("action=none");
  });
});

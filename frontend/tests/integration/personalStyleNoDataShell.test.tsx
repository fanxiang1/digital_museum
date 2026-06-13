import { PersonalStylePage } from "../../src/pages/PersonalStylePage";
import { describe, expect, test } from "vitest";

describe("personal style no-data shell", () => {
  test("renders navigation and empty state for visitor", async () => {
    const output = await PersonalStylePage({ siteId: "empty-site", viewportWidth: 1280 });
    expect(output).toContain("Personal Style Page");
    expect(output).toContain("nav:left-rail:personal-style(active)");
    expect(output).toContain("empty:No published materials yet.");
    expect(output).toContain("action=none");
  });
});

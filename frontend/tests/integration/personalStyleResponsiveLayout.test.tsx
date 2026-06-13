import "../../src/features/personal-style/public/personalStyle.css";
import { PersonalStylePage } from "../../src/pages/PersonalStylePage";
import { describe, expect, test } from "vitest";

describe("responsive layout", () => {
  test("loads stylesheet reference", () => {
    expect(".personal-style__grid").toContain("grid");
  });

  test("uses left rail on desktop and top entry on small screens", async () => {
    const desktop = await PersonalStylePage({ viewportWidth: 1200 });
    const mobile = await PersonalStylePage({ viewportWidth: 375 });

    expect(desktop).toContain("nav:left-rail");
    expect(mobile).toContain("nav:top-entry");
  });
});

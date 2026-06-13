import { renderNavigation } from "../../src/components/navigation/ProfileNavigation";
import { getDefaultProfileTabs } from "../../src/components/navigation/profileTabConfig";
import { describe, expect, test } from "vitest";

describe("active tab state", () => {
  test("marks personal-style as active in navigation output", () => {
    const output = renderNavigation({
      tabs: getDefaultProfileTabs(),
      activeTabId: "personal-style",
      variant: "desktop-left-rail",
    });
    expect(output).toContain("personal-style(active)");
  });
});

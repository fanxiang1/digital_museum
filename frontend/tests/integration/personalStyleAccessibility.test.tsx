import { getA11yAttributes, getKeyboardNextTab } from "../../src/components/navigation/ProfileNavigation";
import { getDefaultProfileTabs } from "../../src/components/navigation/profileTabConfig";
import { describe, expect, test } from "vitest";

describe("personal style accessibility", () => {
  test("exposes semantic navigation attributes", () => {
    const attrs = getA11yAttributes({
      tabs: getDefaultProfileTabs(),
      activeTabId: "personal-style",
      variant: "small-screen-top-entry",
    });

    expect(attrs.role).toBe("navigation");
    expect(attrs["aria-label"]).toBe("Profile navigation");
  });

  test("supports keyboard traversal helper", () => {
    const next = getKeyboardNextTab(
      [
        { id: "about", label: "About", order: 0, enabled: true },
        { id: "personal-style", label: "Personal Style", order: 1, enabled: true },
      ],
      "about",
      "ArrowRight"
    );
    expect(next).toBe("personal-style");
  });
});

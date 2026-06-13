import { renderNavigation } from "../../src/components/navigation/ProfileNavigation";
import type { ProfileTabDefinition } from "../../src/components/navigation/profileTabConfig";
import { describe, expect, test } from "vitest";

describe("future tab configuration", () => {
  test("renders additional enabled tabs while preserving active semantics", () => {
    const tabs: ProfileTabDefinition[] = [
      { id: "personal-style", label: "Personal Style", order: 0, enabled: true },
      { id: "about", label: "About", order: 1, enabled: true },
      { id: "contact", label: "Contact", order: 2, enabled: false },
    ];
    const output = renderNavigation({
      tabs,
      activeTabId: "personal-style",
      variant: "desktop-left-rail",
    });

    expect(output).toContain("personal-style(active)");
    expect(output).toContain("about");
    expect(output).not.toContain("contact");
  });
});

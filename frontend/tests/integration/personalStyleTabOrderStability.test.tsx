import { normalizeTabs } from "../../src/components/navigation/profileTabConfig";
import { describe, expect, test } from "vitest";

describe("tab order stability", () => {
  test("keeps deterministic order by configured index", () => {
    const normalized = normalizeTabs([
      { id: "contact", label: "Contact", order: 2, enabled: true },
      { id: "personal-style", label: "Personal Style", order: 0, enabled: true },
      { id: "about", label: "About", order: 1, enabled: true },
    ]);

    expect(normalized.map((tab) => tab.id)).toEqual(["personal-style", "about", "contact"]);
  });
});

import { nextTab } from "../../src/components/navigation/ProfileTabs";
import { renderPreview } from "../../src/features/personal-style/public/MediaPreviewModal";
import { describe, expect, test } from "vitest";

describe("visitor experience helpers", () => {
  test("moves to personal style tab", () => {
    expect(nextTab("about", "forward")).toBe("personal-style");
  });

  test("renders photo preview label", () => {
    const preview = renderPreview({
      id: "1",
      materialType: "photo",
      title: "Pic",
      description: "",
      displayOrder: 0,
    });
    expect(preview.startsWith("photo:")).toBe(true);
  });
});

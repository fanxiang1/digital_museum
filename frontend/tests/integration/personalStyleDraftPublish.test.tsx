import { renderDraftListTitles } from "../../src/features/personal-style/owner/DraftMaterialList";
import { describe, expect, test } from "vitest";

describe("draft publish list", () => {
  test("filters draft titles only", () => {
    const titles = renderDraftListTitles([
      { title: "Draft", status: "draft" },
      { title: "Published", status: "published" },
    ]);
    expect(titles).toEqual(["Draft"]);
  });
});

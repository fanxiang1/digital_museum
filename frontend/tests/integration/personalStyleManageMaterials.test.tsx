import { reorderMaterials } from "../../src/features/personal-style/owner/MaterialOrderList";
import { describe, expect, test } from "vitest";

describe("manage materials", () => {
  test("reorders materials and rewrites displayOrder", () => {
    const reordered = reorderMaterials(
      [
        { id: "a", displayOrder: 0 },
        { id: "b", displayOrder: 1 },
      ],
      0,
      1
    );
    expect(reordered[0].id).toBe("b");
    expect(reordered[0].displayOrder).toBe(0);
    expect(reordered[1].displayOrder).toBe(1);
  });
});

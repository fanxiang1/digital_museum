import "../../src/features/personal-style/public/personalStyle.css";
import { describe, expect, test } from "vitest";

export type VisualChecklist = {
  typographyHierarchy: boolean;
  spacingRhythm: boolean;
  alignedBlocks: boolean;
};

export function validateVisualConsistency(input: VisualChecklist): boolean {
  return input.typographyHierarchy && input.spacingRhythm && input.alignedBlocks;
}

describe("visual consistency checklist", () => {
  test("passes when all checks are true", () => {
    expect(
      validateVisualConsistency({
        typographyHierarchy: true,
        spacingRhythm: true,
        alignedBlocks: true,
      })
    ).toBe(true);
  });
});

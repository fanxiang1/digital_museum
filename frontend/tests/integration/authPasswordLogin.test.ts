import { describe, expect, test } from "vitest";
import { renderLoginPage } from "../../src/features/auth/LoginPage";
import { renderLockoutNotice } from "../../src/features/auth/components/LockoutNotice";

describe("password login defaults", () => {
  test("renders password method as default", () => {
    const html = renderLoginPage();
    expect(html.includes("用户名+密码")).toBe(true);
    expect(html.includes("auth-method active")).toBe(true);
  });

  test("renders lockout notice", () => {
    const html = renderLockoutNotice(120);
    expect(html.includes("120")).toBe(true);
  });
});


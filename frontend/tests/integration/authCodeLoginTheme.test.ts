import { describe, expect, test } from "vitest";
import { renderLoginMethodSwitcher } from "../../src/features/auth/components/LoginMethodSwitcher";
import { renderRegisterPage } from "../../src/features/auth/RegisterPage";

describe("code login and theme output", () => {
  test("renders both code login methods", () => {
    const html = renderLoginMethodSwitcher("email-code");
    expect(html.includes("邮箱+验证码")).toBe(true);
    expect(html.includes("手机号+验证码")).toBe(true);
  });

  test("register page keeps museum-oriented copy", () => {
    const html = renderRegisterPage();
    expect(html.includes("电子博物馆")).toBe(true);
  });
});


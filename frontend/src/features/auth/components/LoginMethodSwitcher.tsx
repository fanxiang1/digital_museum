export type LoginMethod = "password" | "email-code" | "mobile-code";

export function renderLoginMethodSwitcher(active: LoginMethod): string {
  const methods: Array<{ id: LoginMethod; label: string }> = [
    { id: "password", label: "用户名+密码" },
    { id: "email-code", label: "邮箱+验证码" },
    { id: "mobile-code", label: "手机号+验证码" },
  ];
  return `<div class="auth-method-switcher">${methods
    .map((method) => {
      const cls = method.id === active ? "auth-method active" : "auth-method";
      return `<button data-method="${method.id}" class="${cls}">${method.label}</button>`;
    })
    .join("")}</div>`;
}


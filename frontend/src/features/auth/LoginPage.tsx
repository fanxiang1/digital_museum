import { renderAuthLayout } from "./AuthLayout";
import { renderLockoutNotice } from "./components/LockoutNotice";
import { renderLoginMethodSwitcher, type LoginMethod } from "./components/LoginMethodSwitcher";

type LoginPageOptions = {
  activeMethod?: LoginMethod;
  lockoutSeconds?: number;
};

export function renderLoginPage(options: LoginPageOptions = {}): string {
  const activeMethod = options.activeMethod ?? "password";
  const lockNotice = options.lockoutSeconds && options.lockoutSeconds > 0 ? renderLockoutNotice(options.lockoutSeconds) : "";
  const body = [
    renderLoginMethodSwitcher(activeMethod),
    `<p>默认使用用户名+密码登录，可切换到邮箱或手机号验证码登录。</p>`,
    lockNotice,
  ].join("");
  return renderAuthLayout("登录电子博物馆", body);
}


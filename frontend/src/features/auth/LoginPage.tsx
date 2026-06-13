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
  const codeFieldLabel = activeMethod === "mobile-code" ? "手机号" : "邮箱";
  const body = [
    renderLoginMethodSwitcher(activeMethod),
    `<p>默认使用用户名+密码登录，可切换到邮箱或手机号验证码登录。</p>`,
    `<form id="auth-login-form" class="auth-form">`,
    `<div data-auth-block="password">`,
    `<label class="auth-field">`,
    `<span>用户名</span>`,
    `<input id="auth-login-username" autocomplete="username" placeholder="请输入用户名" />`,
    `</label>`,
    `<label class="auth-field">`,
    `<span>密码</span>`,
    `<input id="auth-login-password" type="password" autocomplete="current-password" placeholder="请输入密码" />`,
    `</label>`,
    `</div>`,
    `<div data-auth-block="code" class="auth-hidden">`,
    `<label class="auth-field">`,
    `<span id="auth-login-contact-label">${codeFieldLabel}</span>`,
    `<input id="auth-login-contact" autocomplete="username" placeholder="请输入邮箱或手机号" />`,
    `</label>`,
    `<div class="auth-field auth-inline">`,
    `<label class="auth-field-grow">`,
    `<span>验证码</span>`,
    `<input id="auth-login-code" autocomplete="one-time-code" placeholder="请输入验证码" />`,
    `</label>`,
    `<button type="button" id="auth-login-send-code">发送验证码</button>`,
    `</div>`,
    `</div>`,
    `<button type="submit" id="auth-login-submit">立即登录</button>`,
    `</form>`,
    `<p id="auth-login-feedback" class="auth-feedback" role="status"></p>`,
    lockNotice,
    `<p class="auth-nav-tip">还没有账号？<a href="#register">去注册</a></p>`,
  ].join("");
  return renderAuthLayout("登录电子博物馆", body);
}


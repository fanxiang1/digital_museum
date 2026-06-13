import { renderAuthLayout } from "./AuthLayout";

export function renderRegisterPage(): string {
  const body = [
    `<form id="auth-register-form" class="auth-form">`,
    `<label class="auth-field">`,
    `<span>注册方式</span>`,
    `<select id="auth-register-channel">`,
    `<option value="mobile">手机号</option>`,
    `<option value="email">邮箱</option>`,
    `</select>`,
    `</label>`,
    `<label class="auth-field">`,
    `<span>手机号 / 邮箱</span>`,
    `<input id="auth-register-contact" autocomplete="username" placeholder="请输入手机号或邮箱" />`,
    `</label>`,
    `<div class="auth-field auth-inline">`,
    `<label class="auth-field-grow">`,
    `<span>验证码</span>`,
    `<input id="auth-register-code" autocomplete="one-time-code" placeholder="请输入验证码" />`,
    `</label>`,
    `<button type="button" id="auth-register-send-code">发送验证码</button>`,
    `</div>`,
    `<label class="auth-field">`,
    `<span>用户名</span>`,
    `<input id="auth-register-username" autocomplete="username" placeholder="设置登录用户名" />`,
    `</label>`,
    `<label class="auth-field">`,
    `<span>密码</span>`,
    `<input id="auth-register-password" type="password" autocomplete="new-password" placeholder="设置登录密码" />`,
    `</label>`,
    `<button type="submit" id="auth-register-submit">立即注册并登录</button>`,
    `</form>`,
    `<p id="auth-register-feedback" class="auth-feedback" role="status"></p>`,
    `<p class="auth-nav-tip">已有账号？<a href="#login">去登录</a></p>`,
  ].join("");
  return renderAuthLayout("注册账号", body);
}


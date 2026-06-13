import { renderAuthLayout } from "./AuthLayout";

export function renderRegisterPage(): string {
  const body = [
    `<p>通过手机号或邮箱完成注册，验证码校验通过后自动登录并进入电子博物馆首页。</p>`,
    `<ul>`,
    `<li>支持手机号注册</li>`,
    `<li>支持邮箱注册</li>`,
    `<li>设置用户名与密码</li>`,
    `</ul>`,
  ].join("");
  return renderAuthLayout("注册账号", body);
}


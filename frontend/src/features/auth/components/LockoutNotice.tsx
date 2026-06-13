export function renderLockoutNotice(remainingSeconds: number): string {
  return `<p class="lockout-notice">密码登录已临时锁定，请在 ${Math.max(0, remainingSeconds)} 秒后重试。</p>`;
}


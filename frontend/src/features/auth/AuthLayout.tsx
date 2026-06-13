import "./auth.css";

export function renderAuthLayout(title: string, body: string): string {
  return `<section class="auth-layout"><h1 class="auth-title">${title}</h1><div class="auth-panel">${body}</div></section>`;
}


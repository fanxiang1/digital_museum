import { createCodeLoginAction } from "./codeLoginActions";
import type { LoginMethod } from "./components/LoginMethodSwitcher";
import { createRegistrationAction } from "./registerActions";
import { usePostAuthRedirect } from "./usePostAuthRedirect";
import { loginWithPassword } from "../../services/authApi";

function toErrorMessage(error: unknown): string {
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return "请求失败，请稍后重试";
}

function setFeedback(node: HTMLElement | null, message: string, isError = false) {
  if (!node) {
    return;
  }
  node.textContent = message;
  node.classList.toggle("error", isError);
}

function setButtonLoading(button: HTMLButtonElement | null, loadingText: string, loading: boolean) {
  if (!button) {
    return;
  }
  if (loading) {
    button.dataset.originText = button.textContent ?? "";
    button.textContent = loadingText;
    button.disabled = true;
    return;
  }
  button.textContent = button.dataset.originText || button.textContent;
  button.disabled = false;
}

export function initRegisterPage(root: HTMLElement) {
  const form = root.querySelector<HTMLFormElement>("#auth-register-form");
  if (!form) {
    return;
  }
  const channel = root.querySelector<HTMLSelectElement>("#auth-register-channel");
  const contact = root.querySelector<HTMLInputElement>("#auth-register-contact");
  const code = root.querySelector<HTMLInputElement>("#auth-register-code");
  const username = root.querySelector<HTMLInputElement>("#auth-register-username");
  const password = root.querySelector<HTMLInputElement>("#auth-register-password");
  const sendCodeBtn = root.querySelector<HTMLButtonElement>("#auth-register-send-code");
  const submitBtn = root.querySelector<HTMLButtonElement>("#auth-register-submit");
  const feedback = root.querySelector<HTMLElement>("#auth-register-feedback");

  const registerAction = createRegistrationAction();
  const redirect = usePostAuthRedirect();

  sendCodeBtn?.addEventListener("click", async () => {
    const selectedChannel = (channel?.value === "email" ? "email" : "mobile") as "email" | "mobile";
    const contactValue = contact?.value.trim() ?? "";
    if (!contactValue) {
      setFeedback(feedback, "请先填写手机号或邮箱", true);
      return;
    }
    setButtonLoading(sendCodeBtn, "发送中...", true);
    try {
      const result = await registerAction.requestCode(selectedChannel, contactValue);
      const debugHint = result.debugCode ? `（调试验证码：${result.debugCode}）` : "";
      setFeedback(feedback, `验证码已发送，请在 ${result.expiresInSeconds} 秒内完成验证${debugHint}`);
    } catch (error) {
      setFeedback(feedback, toErrorMessage(error), true);
    } finally {
      setButtonLoading(sendCodeBtn, "发送中...", false);
    }
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const selectedChannel = (channel?.value === "email" ? "email" : "mobile") as "email" | "mobile";
    const contactValue = contact?.value.trim() ?? "";
    const usernameValue = username?.value.trim() ?? "";
    const passwordValue = password?.value.trim() ?? "";
    const codeValue = code?.value.trim() ?? "";
    if (!contactValue || !usernameValue || !passwordValue || !codeValue) {
      setFeedback(feedback, "请完整填写注册信息", true);
      return;
    }
    setButtonLoading(submitBtn, "注册中...", true);
    try {
      const result = await registerAction.submit({
        channel: selectedChannel,
        contactValue,
        username: usernameValue,
        password: passwordValue,
        verificationCode: codeValue,
      });
      localStorage.setItem("auth_token", result.session);
      setFeedback(feedback, "注册成功，正在跳转...");
      window.location.hash = redirect.resolve(result.redirectTo).replace(/^\//, "");
    } catch (error) {
      setFeedback(feedback, toErrorMessage(error), true);
    } finally {
      setButtonLoading(submitBtn, "注册中...", false);
    }
  });
}

export function initLoginPage(root: HTMLElement) {
  const form = root.querySelector<HTMLFormElement>("#auth-login-form");
  if (!form) {
    return;
  }

  const methodButtons = Array.from(root.querySelectorAll<HTMLButtonElement>(".auth-method-switcher .auth-method"));
  const passwordBlock = root.querySelector<HTMLElement>('[data-auth-block="password"]');
  const codeBlock = root.querySelector<HTMLElement>('[data-auth-block="code"]');
  const contactLabel = root.querySelector<HTMLElement>("#auth-login-contact-label");

  const username = root.querySelector<HTMLInputElement>("#auth-login-username");
  const password = root.querySelector<HTMLInputElement>("#auth-login-password");
  const contact = root.querySelector<HTMLInputElement>("#auth-login-contact");
  const code = root.querySelector<HTMLInputElement>("#auth-login-code");
  const sendCodeBtn = root.querySelector<HTMLButtonElement>("#auth-login-send-code");
  const submitBtn = root.querySelector<HTMLButtonElement>("#auth-login-submit");
  const feedback = root.querySelector<HTMLElement>("#auth-login-feedback");

  const codeLoginAction = createCodeLoginAction();
  const redirect = usePostAuthRedirect();
  let activeMethod: LoginMethod = "password";

  const syncMethodView = () => {
    const isPassword = activeMethod === "password";
    passwordBlock?.classList.toggle("auth-hidden", !isPassword);
    codeBlock?.classList.toggle("auth-hidden", isPassword);
    if (contactLabel) {
      contactLabel.textContent = activeMethod === "mobile-code" ? "手机号" : "邮箱";
    }
    methodButtons.forEach((button) => {
      button.classList.toggle("active", button.dataset.method === activeMethod);
    });
  };

  methodButtons.forEach((button) => {
    button.addEventListener("click", (event) => {
      event.preventDefault();
      const method = (button.dataset.method ?? "password") as LoginMethod;
      activeMethod = method;
      setFeedback(feedback, "");
      syncMethodView();
    });
  });

  sendCodeBtn?.addEventListener("click", async () => {
    if (activeMethod === "password") {
      return;
    }
    const contactValue = contact?.value.trim() ?? "";
    if (!contactValue) {
      setFeedback(feedback, "请先填写邮箱或手机号", true);
      return;
    }
    setButtonLoading(sendCodeBtn, "发送中...", true);
    try {
      const result = await codeLoginAction.requestCode(activeMethod, contactValue);
      const debugHint = result.debugCode ? `（调试验证码：${result.debugCode}）` : "";
      setFeedback(feedback, `验证码已发送，请在 ${result.expiresInSeconds} 秒内登录${debugHint}`);
    } catch (error) {
      setFeedback(feedback, toErrorMessage(error), true);
    } finally {
      setButtonLoading(sendCodeBtn, "发送中...", false);
    }
  });

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    setButtonLoading(submitBtn, "登录中...", true);
    try {
      if (activeMethod === "password") {
        const usernameValue = username?.value.trim() ?? "";
        const passwordValue = password?.value.trim() ?? "";
        if (!usernameValue || !passwordValue) {
          setFeedback(feedback, "请填写用户名和密码", true);
          return;
        }
        const result = await loginWithPassword({ username: usernameValue, password: passwordValue });
        localStorage.setItem("auth_token", result.session);
      } else {
        const contactValue = contact?.value.trim() ?? "";
        const codeValue = code?.value.trim() ?? "";
        if (!contactValue || !codeValue) {
          setFeedback(feedback, "请填写联系方式和验证码", true);
          return;
        }
        const result = await codeLoginAction.submit(activeMethod, contactValue, codeValue);
        localStorage.setItem("auth_token", result.session);
      }
      setFeedback(feedback, "登录成功，正在跳转...");
      window.location.hash = redirect.resolve("/").replace(/^\//, "");
    } catch (error) {
      setFeedback(feedback, toErrorMessage(error), true);
    } finally {
      setButtonLoading(submitBtn, "登录中...", false);
    }
  });

  syncMethodView();
}

import { apiRequest } from "./apiClient";

export type SendCodeInput = {
  purpose: "register" | "login";
  channel: "email" | "mobile";
  contactValue: string;
};

export type SendCodeResponse = {
  challengeId: string;
  expiresInSeconds: number;
  resendCooldownSeconds: number;
  debugCode?: string;
};

export type RegisterInput = {
  channel: "email" | "mobile";
  contactValue: string;
  challengeId: string;
  verificationCode: string;
  username: string;
  password: string;
};

export type RegisterResponse = {
  accountId: string;
  username: string;
  session: string;
  redirectTo: string;
};

export type PasswordLoginInput = {
  username: string;
  password: string;
};

export type PasswordLoginResponse = {
  accountId: string;
  session: string;
};

export type CodeLoginInput = {
  channel: "email" | "mobile";
  contactValue: string;
  challengeId: string;
  verificationCode: string;
};

export type CodeLoginResponse = {
  accountId: string;
  session: string;
};

export type SessionResponse = {
  authenticated: boolean;
  accountId?: string;
  username?: string;
};

export function sendCode(input: SendCodeInput): Promise<SendCodeResponse> {
  return apiRequest<SendCodeResponse>("/api/auth/code/send", {
    method: "POST",
    body: input,
  });
}

export function registerAccount(input: RegisterInput): Promise<RegisterResponse> {
  return apiRequest<RegisterResponse>("/api/auth/register", {
    method: "POST",
    body: input,
  });
}

export function loginWithPassword(input: PasswordLoginInput): Promise<PasswordLoginResponse> {
  return apiRequest<PasswordLoginResponse>("/api/auth/login/password", {
    method: "POST",
    body: input,
  });
}

export function loginWithCode(input: CodeLoginInput): Promise<CodeLoginResponse> {
  return apiRequest<CodeLoginResponse>("/api/auth/login/code", {
    method: "POST",
    body: input,
  });
}

export function fetchAuthSession(token?: string): Promise<SessionResponse> {
  return apiRequest<SessionResponse>("/api/auth/session", {
    token,
  });
}


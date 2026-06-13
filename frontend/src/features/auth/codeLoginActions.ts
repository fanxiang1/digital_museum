import { loginWithCode, sendCode, type CodeLoginResponse, type SendCodeResponse } from "../../services/authApi";
import type { LoginMethod } from "./components/LoginMethodSwitcher";

function channelFromMethod(method: LoginMethod): "email" | "mobile" {
  return method === "mobile-code" ? "mobile" : "email";
}

export function createCodeLoginAction() {
  let latestChallenge: SendCodeResponse | null = null;

  return {
    async requestCode(method: LoginMethod, contactValue: string): Promise<SendCodeResponse> {
      const channel = channelFromMethod(method);
      latestChallenge = await sendCode({ purpose: "login", channel, contactValue });
      return latestChallenge;
    },
    async submit(method: LoginMethod, contactValue: string, verificationCode: string, challengeId?: string): Promise<CodeLoginResponse> {
      const channel = channelFromMethod(method);
      const resolvedChallenge = challengeId ?? latestChallenge?.challengeId;
      if (!resolvedChallenge) {
        throw new Error("challenge id required");
      }
      return loginWithCode({
        channel,
        contactValue,
        challengeId: resolvedChallenge,
        verificationCode,
      });
    },
  };
}


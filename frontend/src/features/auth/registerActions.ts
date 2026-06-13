import { registerAccount, sendCode, type RegisterResponse, type SendCodeResponse } from "../../services/authApi";

export function createRegistrationAction() {
  let latestChallenge: SendCodeResponse | null = null;

  return {
    async requestCode(channel: "email" | "mobile", contactValue: string): Promise<SendCodeResponse> {
      latestChallenge = await sendCode({ purpose: "register", channel, contactValue });
      return latestChallenge;
    },
    async submit(input: {
      channel: "email" | "mobile";
      contactValue: string;
      username: string;
      password: string;
      verificationCode: string;
      challengeId?: string;
    }): Promise<RegisterResponse> {
      const challengeId = input.challengeId ?? latestChallenge?.challengeId;
      if (!challengeId) {
        throw new Error("challenge id required");
      }
      return registerAccount({
        channel: input.channel,
        contactValue: input.contactValue,
        challengeId,
        verificationCode: input.verificationCode,
        username: input.username,
        password: input.password,
      });
    },
  };
}


import { fetchAuthSession } from "../../services/authApi";

export type AuthSessionState = {
  authenticated: boolean;
  accountId?: string;
  username?: string;
};

export async function useAuthSession(token?: string): Promise<AuthSessionState> {
  try {
    const session = await fetchAuthSession(token);
    return {
      authenticated: session.authenticated,
      accountId: session.accountId,
      username: session.username,
    };
  } catch {
    return { authenticated: false };
  }
}


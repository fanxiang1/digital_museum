export function useOwnerGuard(currentToken: string | undefined) {
  const expected = (import.meta.env.VITE_OWNER_TOKEN as string | undefined) ?? "local-owner-token";
  const isOwner = currentToken === expected;
  return {
    isOwner,
    expectedToken: expected,
    assertOwner(): void {
      if (!isOwner) {
        throw new Error("Owner permission required");
      }
    },
  };
}

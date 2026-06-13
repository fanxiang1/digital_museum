export function usePostAuthRedirect() {
  return {
    resolve(target?: string): string {
      if (target && target.trim().length > 0) {
        return target;
      }
      return "/";
    },
  };
}


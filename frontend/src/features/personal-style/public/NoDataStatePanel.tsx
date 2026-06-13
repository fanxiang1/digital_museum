export function renderNoDataState(options: {
  message: string;
  showOwnerCta: boolean;
  ownerActionLabel?: string;
}): string {
  const action = options.showOwnerCta ? options.ownerActionLabel ?? "go-create-personal-style" : "none";
  return `empty:${options.message}:action=${action}`;
}

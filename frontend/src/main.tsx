import { PersonalStylePage } from "./pages/PersonalStylePage";

export async function AppRoot() {
  const app = document.getElementById("app");
  if (!app) {
    return;
  }

  const content = await PersonalStylePage();
  app.textContent = content;
}

void AppRoot();

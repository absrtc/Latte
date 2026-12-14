import { StrictMode, type ComponentType } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import App from "./components/app";
import Overlay, { type Panel } from "./components/overlay";

const studio = Object.values(import.meta.glob<ComponentType>("./components/studio/studio.tsx", { eager: true, import: "default" }))[0];

const queryClient = new QueryClient();
const StudioPage = studio ?? (() => null);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {studio && (window.__latteStudio || location.hash === "#studio") ? <StudioPage /> : window.__latteOverlay || location.hash.startsWith("#overlay") ? <Overlay panel={window.__latteOverlay ?? ((location.hash.split("-")[1] || "status") as Panel)} /> : <App />}
    </QueryClientProvider>
  </StrictMode>,
);

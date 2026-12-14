import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import App from "./components/app";
import Overlay, { type Panel } from "./components/overlay";
import Studio from "./components/studio/studio";

const queryClient = new QueryClient();

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {window.__latteStudio || location.hash === "#studio" ? <Studio /> : window.__latteOverlay || location.hash.startsWith("#overlay") ? <Overlay panel={window.__latteOverlay ?? ((location.hash.split("-")[1] || "status") as Panel)} /> : <App />}
    </QueryClientProvider>
  </StrictMode>,
);

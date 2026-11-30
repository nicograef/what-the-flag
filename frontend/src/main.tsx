import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router/dom";
import { Providers } from "@/app/providers";
import { router } from "@/app/router";
import { registerServiceWorker } from "@/app/service-worker";
import { listenForInstallPrompt } from "@/features/install/install-offer";
import { createApiClient } from "@/lib/api";
import { createQueryClient } from "@/lib/query-client";
import "./index.css";

listenForInstallPrompt();
if (import.meta.env.PROD) registerServiceWorker(router);

const container = document.querySelector("#root");
if (container === null) throw new Error("no #root element");

createRoot(container).render(
  <StrictMode>
    <Providers
      api={createApiClient({ fetch })}
      queryClient={createQueryClient()}
    >
      <RouterProvider router={router} />
    </Providers>
  </StrictMode>,
);

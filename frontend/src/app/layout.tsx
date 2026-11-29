import type { ReactNode } from "react";
import { cn } from "cn";
import { Outlet, useMatch } from "react-router";
import { Footer } from "@/app/footer";
import { Navbar } from "@/app/navbar";

/** The play route has no site header; its own header takes the top inset. Only home and the share page have the footer. */
export function Layout(): ReactNode {
  const playing = useMatch("/play/:runId") !== null;
  const home = useMatch("/") !== null;
  const share = useMatch("/s/:shareId") !== null;

  return (
    <div className={cn("flex flex-col", playing ? "h-dvh" : "min-h-svh")}>
      {!playing && <Navbar />}
      <main
        className={cn(
          "mx-auto flex w-full max-w-md flex-1 flex-col px-5",
          playing
            ? "min-h-0 overflow-y-auto overscroll-y-contain pt-[max(1rem,env(safe-area-inset-top))]"
            : home || share
              ? "pt-2 pb-1"
              : "pt-2 pb-6",
        )}
      >
        <Outlet />
      </main>
      {(home || share) && <Footer />}
    </div>
  );
}

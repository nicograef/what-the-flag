import type { ReactNode } from "react";
import { cn } from "cn";
import { Outlet, useMatches } from "react-router";
import { Footer } from "@/app/footer";
import { Navbar } from "@/app/navbar";
import { hasTrait } from "@/app/route-traits";

/** The play route has no site header; its own header takes the top inset. */
export function Layout(): ReactNode {
  const handles = useMatches().map((match) => match.handle);
  const playing = hasTrait(handles, "playing");
  const footer = hasTrait(handles, "footer");

  return (
    <div className={cn("flex flex-col", playing ? "h-dvh" : "min-h-svh")}>
      {!playing && <Navbar />}
      <main
        className={cn(
          "mx-auto flex w-full max-w-md flex-1 flex-col px-5",
          playing &&
            "min-h-0 overflow-y-auto overscroll-y-contain pt-[max(1rem,env(safe-area-inset-top))]",
          !playing && "pt-2",
          !playing && !footer && "pb-6",
        )}
      >
        <Outlet />
      </main>
      {footer && <Footer />}
    </div>
  );
}

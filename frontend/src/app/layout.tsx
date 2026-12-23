import { useLayoutEffect, type ReactNode } from "react";
import { cn } from "cn";
import {
  NavigationType,
  Outlet,
  useLocation,
  useMatches,
  useNavigationType,
} from "react-router";
import { Footer } from "@/app/footer";
import { Navbar } from "@/app/navbar";
import { hasTrait } from "@/app/route-traits";

/** The play route has no site header; its own header takes the top inset. */
export function Layout(): ReactNode {
  const handles = useMatches().map((match) => match.handle);
  const playing = hasTrait(handles, "playing");
  const footer = hasTrait(handles, "footer");
  const { pathname } = useLocation();
  const navigation = useNavigationType();

  // A new page opens at its top; on back and forward the browser restores the scroll itself.
  useLayoutEffect(() => {
    if (navigation !== NavigationType.Pop) window.scrollTo(0, 0);
    // oxlint-disable-next-line react/exhaustive-effect-dependencies -- The pathname is the trigger.
  }, [pathname, navigation]);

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

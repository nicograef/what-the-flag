import type { ReactNode } from "react";
import { Trophy } from "lucide-react";
import { Link, useMatch } from "react-router";
import { messages } from "@/app/messages";
import { brandMark } from "@/lib/brand-mark";
import { useLocale } from "@/lib/i18n/locale";
import { useMessages } from "@/lib/i18n/messages";

const control =
  "flex size-11 items-center justify-center rounded text-base font-extrabold text-foreground";

/** The site header: the wordmark, the leaderboard link (except on the leaderboard) and the language switch. */
export function Navbar(): ReactNode {
  const t = useMessages(messages);
  const { locale, setLocale } = useLocale();
  const other = locale === "de" ? "en" : "de";
  const onLeaderboard = useMatch("/leaderboard") !== null;

  return (
    <header className="pt-[env(safe-area-inset-top)]">
      <nav className="mx-auto flex h-14 max-w-md items-center justify-between pr-3 pl-5">
        <Link
          to="/"
          className="flex min-h-11 items-center gap-2 rounded text-xl font-black whitespace-nowrap font-stretch-[75%]"
        >
          <svg aria-hidden="true" viewBox="0 0 32 32" className="size-6">
            <path className="fill-outline" d={brandMark.pole} />
            {/* The stroke is gold on gold in dark and the navy edge the light ground needs. */}
            <path
              className="fill-accent stroke-action"
              strokeWidth={1.5}
              d={brandMark.pennant}
            />
          </svg>
          {t.brand}
        </Link>
        <div className="flex items-center">
          {!onLeaderboard && (
            <Link
              to="/leaderboard"
              aria-label={t.leaderboard}
              className={control}
            >
              <Trophy aria-hidden="true" className="size-6" />
            </Link>
          )}
          <button
            type="button"
            className={control}
            lang={other}
            aria-label={t.switchLocale}
            onClick={() => setLocale(other)}
          >
            {t.switchLocaleShort}
          </button>
        </div>
      </nav>
    </header>
  );
}

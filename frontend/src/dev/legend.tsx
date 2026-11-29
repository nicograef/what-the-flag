import type { ReactNode } from "react";
import { CircleAlert, WifiOff } from "lucide-react";
import { Banner } from "@/components/ui/banner";
import { Button } from "@/components/ui/button";
import { Glyph, type Kind } from "@/components/ui/glyphs";
import { HoldButton } from "@/components/ui/hold-button";
import { StatPair } from "@/components/ui/stat-pair";

const kinds: Kind[] = [
  "flag",
  "name",
  "capital",
  "region",
  "currency",
  "language",
  "calling_code",
  "neighbour",
];

const swatches = [
  "background",
  "surface",
  "option",
  "rule",
  "foreground",
  "foreground-muted",
  "emphasis",
  "action",
  "action-ink",
  "outline",
  "timer-track",
  "timer-fill",
  "success",
  "danger",
  "accent",
  "not-background",
  "not-option",
  "not-ink",
  "record-background",
  "record-ink",
];

/** The shared parts and tokens in one column, for comparison with the handoff's legend and palette. */
export function Legend(): ReactNode {
  return (
    <main className="mx-auto flex max-w-md flex-col gap-5 px-5 py-6">
      <div className="grid grid-cols-6 gap-1.5">
        {swatches.map((token) => (
          <div key={token} className="flex flex-col gap-0.5">
            <span
              className="h-8 rounded border border-rule"
              style={{ background: `var(--${token})` }}
            />
            <span className="truncate text-[9px] text-foreground-muted">
              {token}
            </span>
          </div>
        ))}
      </div>
      <div className="grid grid-cols-2 gap-2">
        {kinds.map((kind) => (
          <div
            key={kind}
            className="flex items-center gap-3 rounded bg-surface p-2"
          >
            <span className="flex size-11 items-center justify-center bg-action text-action-ink">
              <Glyph kind={kind} className="size-7" />
            </span>
            <span className="text-lg font-extrabold font-stretch-[80%]">
              {kind}
            </span>
          </div>
        ))}
      </div>
      <div className="flex items-center gap-4 text-foreground-muted">
        <Glyph kind="podium" label="podium" className="size-8" />
        <Glyph kind="too_fast" label="too fast" className="size-8" />
        <span className="flex size-11 items-center justify-center bg-danger text-danger-ink">
          <Glyph kind="too_fast" className="size-7" />
        </span>
      </div>
      <StatPair
        cells={[
          { label: "Rekord", value: 23, glyph: "trophy" },
          {
            label: "Platz",
            value: 148,
            glyph: "podium",
            to: "/leaderboard",
            emphasis: true,
          },
        ]}
      />
      <div className="bg-record-background p-4">
        <StatPair
          tone="record"
          cells={[
            { label: "Vorher", value: 23, glyph: "trophy" },
            { label: "Platz", value: 12, glyph: "podium", to: "/leaderboard" },
          ]}
        />
      </div>
      <Button>Spielen</Button>
      <HoldButton
        label="Starten"
        holdLabel="Halten zum Starten"
        onCommit={() => {}}
      />
      <Button variant="secondary">Nochmal</Button>
      <label className="flex flex-col gap-2">
        <span className="text-base font-extrabold">Name</span>
        <input
          defaultValue="Nico"
          className="h-14 rounded border-2 border-outline bg-surface px-4 text-xl font-semibold"
        />
      </label>
      <Banner
        tone="danger"
        icon={<WifiOff aria-hidden="true" />}
        action={{ label: "Jetzt senden", onClick: () => {} }}
      >
        Keine Verbindung. Wir senden deine Antwort gleich.
      </Banner>
      <Banner tone="warning" icon={<CircleAlert aria-hidden="true" />}>
        Willkommen zurück. Die Uhr lief weiter.
      </Banner>
    </main>
  );
}

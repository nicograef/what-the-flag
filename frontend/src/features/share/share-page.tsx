import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useParams } from "react-router";
import { meQuery } from "@/features/play/api";
import { messages as playMessages } from "@/features/play/messages";
import { NameForm } from "@/features/play/name-form";
import { shareQuery } from "@/features/share/api";
import { dareTarget } from "@/features/share/dare";
import { messages } from "@/features/share/messages";
import { useApiClient } from "@/lib/api";
import { useMessages } from "@/lib/i18n/messages";

/** A score in a gold medallion. */
export function Medallion({ score }: { score: number }): ReactNode {
  const t = useMessages(messages);
  return (
    <p className="my-3.5 flex size-[148px] flex-col items-center justify-center rounded-full bg-accent text-accent-ink shadow-[0_0_0_10px_var(--color-surface),0_0_0_12px_var(--color-border)]">
      <span className="text-[72px] leading-[0.85] font-extrabold tabular-nums">
        {score}
      </span>
      <span className="text-[15px] font-bold">{t.inARow}</span>
    </p>
  );
}

/** "{name} fordert dich heraus" with the name in accent, wherever the locale puts it. */
function ChallengedBy({ name }: { name: string }): ReactNode {
  const t = useMessages(messages);
  const [before = "", after = ""] = t.challengedBy("\u0000").split("\u0000");
  return (
    <h1 className="text-[26px] font-extrabold">
      {before}
      <span className="text-accent">{name}</span>
      {after}
    </h1>
  );
}

/**
 * `/s/:shareId`: the sharer's name, score and dare, or home's headline when the lookup fails in any way.
 * The start works at once and never waits for the share.
 */
export function SharePage(): ReactNode {
  const play = useMessages(playMessages);
  const t = useMessages(messages);
  const api = useApiClient();
  const shareId = useParams().shareId ?? "";
  const me = useQuery(meQuery(api));
  const share = useQuery(shareQuery(api, shareId));
  const found = share.data;

  let head: ReactNode;
  if (share.isPending) {
    head = <div aria-hidden="true" className="h-[242px]" />;
  } else if (found) {
    head = (
      <>
        <ChallengedBy name={found.name} />
        <Medallion score={found.score} />
        <p className="text-[17px] text-foreground-soft">
          {t.target(dareTarget(found.score))}
        </p>
      </>
    );
  } else {
    head = (
      <h1 className="max-w-[11ch] text-[44px] leading-none font-extrabold text-balance short:text-[34px]">
        {play.headline}
      </h1>
    );
  }

  return (
    <section className="flex flex-1 flex-col gap-3.5">
      <div className="flex flex-1 flex-col items-center justify-center gap-1 text-center">
        {head}
      </div>
      <NameForm
        lastName={me.data?.lastName ?? null}
        action={found ? "accept" : "start"}
        fromShare
      />
    </section>
  );
}

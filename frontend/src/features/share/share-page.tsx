import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { useParams } from "react-router";
import { StatPair } from "@/components/ui/stat-pair";
import { meQuery } from "@/features/play/api";
import { FlagGrid, HomeHeadline } from "@/features/play/home-page";
import { messages as playMessages } from "@/features/play/messages";
import { NameForm } from "@/features/play/name-form";
import { shareQuery } from "@/features/share/api";
import { dareTarget } from "@/features/share/dare";
import { messages } from "@/features/share/messages";
import { useApiClient } from "@/lib/api";
import { useMessages } from "@/lib/i18n/messages";

/** "{name} fordert dich heraus" with the name in emphasis, wherever the locale puts it. */
function ChallengedBy({ name }: { name: string }): ReactNode {
  const t = useMessages(messages);
  const [before = "", after = ""] = t.challengedBy("\u0000").split("\u0000");
  return (
    <h1 className="text-[44px] leading-none font-black font-stretch-[70%]">
      {before}
      <span className="text-emphasis">{name}</span>
      {after}
    </h1>
  );
}

/**
 * `/s/:shareId`: the sharer's name, score and target, or home's headline when the lookup fails in any way.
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
    head = <div aria-hidden="true" className="h-[180px]" />;
  } else if (found) {
    head = (
      <>
        <ChallengedBy name={found.name} />
        <StatPair
          cells={[
            { label: t.sharedScore, value: found.score, glyph: "trophy" },
            {
              label: t.yourTarget,
              value: dareTarget(found.score),
              emphasis: true,
            },
          ]}
        />
      </>
    );
  } else {
    head = <HomeHeadline />;
  }

  return (
    <section className="flex flex-1 flex-col gap-3">
      <FlagGrid />
      <div className="flex flex-1 flex-col justify-center gap-2.5">
        {head}
        <p className="text-base leading-[1.35] text-foreground-muted">
          {play.rules}
        </p>
      </div>
      <NameForm
        lastName={me.data?.lastName ?? null}
        action={found ? "accept" : "start"}
        fromShare
      />
    </section>
  );
}

import { createBrowserRouter, type RouteObject } from "react-router";
import { Layout } from "@/app/layout";
import { NotFoundPage } from "@/app/not-found-page";
import type { RouteTraits } from "@/app/route-traits";
import { CreditsPage } from "@/features/legal/credits-page";
import { PrivacyPage } from "@/features/legal/privacy-page";
import { LeaderboardPage } from "@/features/leaderboard/leaderboard-page";
import { HomePage } from "@/features/play/home-page";
import { PlayPage } from "@/features/play/play-page";
import { SharePage } from "@/features/share/share-page";

const playing: RouteTraits = { playing: true };
const footer: RouteTraits = { footer: true };

export const routes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      { index: true, element: <HomePage />, handle: footer },
      { path: "play/:runId", element: <PlayPage />, handle: playing },
      { path: "leaderboard", element: <LeaderboardPage /> },
      { path: "s/:shareId", element: <SharePage />, handle: footer },
      { path: "credits", element: <CreditsPage /> },
      { path: "privacy", element: <PrivacyPage /> },
      { path: "*", element: <NotFoundPage /> },
    ],
  },
];

export const router = createBrowserRouter(routes);

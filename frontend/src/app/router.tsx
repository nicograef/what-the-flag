import { createBrowserRouter, type RouteObject } from "react-router";
import { Layout } from "@/app/layout";
import { NotFoundPage } from "@/app/not-found-page";
import { CreditsPage } from "@/features/legal/credits-page";
import { PrivacyPage } from "@/features/legal/privacy-page";
import { LeaderboardPage } from "@/features/leaderboard/leaderboard-page";
import { HomePage } from "@/features/play/home-page";
import { PlayPage } from "@/features/play/play-page";
import { SharePage } from "@/features/share/share-page";

export const routes: RouteObject[] = [
  {
    element: <Layout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: "play/:runId", element: <PlayPage /> },
      { path: "leaderboard", element: <LeaderboardPage /> },
      { path: "s/:shareId", element: <SharePage /> },
      { path: "credits", element: <CreditsPage /> },
      { path: "privacy", element: <PrivacyPage /> },
      { path: "*", element: <NotFoundPage /> },
    ],
  },
];

export const router = createBrowserRouter(routes);

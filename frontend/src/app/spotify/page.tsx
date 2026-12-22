import type { Metadata } from "next";
import { SpotifyPage } from "@/components/RoutePages";

export const metadata: Metadata = { title: "Spotify live lyrics — SingKana" };

export default function Page() {
  return <SpotifyPage />;
}

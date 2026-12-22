import type { Metadata } from "next";
import { YouTubePage } from "@/components/RoutePages";

export const metadata: Metadata = { title: "YouTube live lyrics — SingKana" };

export default function Page() {
  return <YouTubePage />;
}

import { Suspense } from "react";
import { SongPage } from "@/components/RoutePages";
import { FullPageLoading } from "@/components/StateViews";

// The song key comes from the URL (?key=), which isn't known when the page
// is prerendered: show a loading shell until the browser reads it.
export default function Page() {
  return (
    <Suspense fallback={<FullPageLoading />}>
      <SongPage />
    </Suspense>
  );
}

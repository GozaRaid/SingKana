"use client";

import { useState, type ReactNode } from "react";
import { QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { isUnauthorized } from "@/lib/api";
import { markLoggedOut, queryKeys } from "@/lib/queries";

function makeClient(): QueryClient {
  const qc: QueryClient = new QueryClient({
    queryCache: new QueryCache({
      // A 401 from any protected endpoint means the session is gone
      // (logged out elsewhere, or the refresh token was revoked).
      onError: (err, query) => {
        if (isUnauthorized(err) && query.queryKey[0] !== queryKeys.auth[0]) markLoggedOut(qc);
      },
    }),
    defaultOptions: {
      queries: { refetchOnWindowFocus: false },
    },
  });
  return qc;
}

export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(makeClient);
  return (
    <QueryClientProvider client={client}>
      <TooltipProvider delayDuration={300}>
        {children}
        <Toaster theme="dark" position="bottom-center" />
      </TooltipProvider>
    </QueryClientProvider>
  );
}

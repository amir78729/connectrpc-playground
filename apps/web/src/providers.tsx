import { TransportProvider } from "@connectrpc/connect-query";
import { createApiTransport } from "@repo/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

const baseUrl = import.meta.env.VITE_API_URL || window.location.origin;
const token = import.meta.env.VITE_DEV_TOKEN || "dev-token";

export function AppProviders({ children }: { children: ReactNode }) {
  // Create once per app instance; React StrictMode may render twice in dev.
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 10_000,
            retry: 1,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );
  const [transport] = useState(() => createApiTransport({ baseUrl, token }));

  return (
    <TransportProvider transport={transport}>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </TransportProvider>
  );
}

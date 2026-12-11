import { create } from "@bufbuild/protobuf";
import { createClient } from "@connectrpc/connect";
import { useTransport } from "@connectrpc/connect-query";
import { GetOrderResponseSchema, OrderService, parseApiError } from "@repo/api-client";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { listQueryKey, orderQueryKey } from "./queries";

export type OrderStreamState = {
  connected: boolean;
  error: string | null;
};

/**
 * Subscribe to WatchOrder and write each pushed order into the TanStack Query
 * cache. The cache remains the single source of truth for the UI.
 */
export function useOrderStream(orderId: string | null): OrderStreamState {
  const transport = useTransport();
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!orderId) {
      setConnected(false);
      setError(null);
      return;
    }

    const client = createClient(OrderService, transport);
    const controller = new AbortController();
    setConnected(true);
    setError(null);

    void (async () => {
      try {
        for await (const message of client.watchOrder(
          { id: orderId },
          { signal: controller.signal },
        )) {
          if (!message.order) continue;
          queryClient.setQueryData(
            orderQueryKey(transport, orderId),
            create(GetOrderResponseSchema, { order: message.order }),
          );
          // The list is paginated, so refresh the visible pages instead of
          // trying to patch every page by hand.
          void queryClient.invalidateQueries({ queryKey: listQueryKey(transport) });
        }
      } catch (caught) {
        if (controller.signal.aborted) return;
        setError(parseApiError(caught).message);
      } finally {
        if (!controller.signal.aborted) setConnected(false);
      }
    })();

    return () => {
      controller.abort();
      setConnected(false);
    };
  }, [orderId, queryClient, transport]);

  return { connected, error };
}

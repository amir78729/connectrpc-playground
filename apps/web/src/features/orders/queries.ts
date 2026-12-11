import type { Transport } from "@connectrpc/connect";
import { createConnectQueryKey } from "@connectrpc/connect-query";
import { OrderService } from "@repo/api-client";

export const PAGE_SIZE = 20;

// The infinite query key must match the first page input exactly. Keeping it
// in one place prevents cache updates from silently missing.
export const LIST_INPUT = { pageSize: PAGE_SIZE, pageToken: "" } as const;

export function listQueryKey(transport: Transport) {
  return createConnectQueryKey({
    schema: OrderService.method.listOrders,
    input: LIST_INPUT,
    pageParamKey: "pageToken",
    cardinality: "infinite",
    transport,
  });
}

export function orderQueryKey(transport: Transport, id: string) {
  return createConnectQueryKey({
    schema: OrderService.method.getOrder,
    input: { id },
    cardinality: "finite",
    transport,
  });
}

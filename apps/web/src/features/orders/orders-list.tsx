import { useInfiniteQuery } from "@connectrpc/connect-query";
import { OrderService, parseApiError } from "@repo/api-client";
import { ChevronDown, Loader2, PackageOpen } from "lucide-react";
import { ErrorNote } from "@/components/error-note";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";
import { formatMoney, formatTimestamp } from "./format";
import { OrderStatusBadge } from "./order-status-badge";
import { LIST_INPUT, PAGE_SIZE } from "./queries";

type Props = {
  selectedId: string | null;
  onSelect: (id: string) => void;
};

export function OrdersList({ selectedId, onSelect }: Props) {
  const query = useInfiniteQuery(OrderService.method.listOrders, LIST_INPUT, {
    pageParamKey: "pageToken",
    getNextPageParam: (lastPage) => lastPage.nextPageToken || undefined,
  });

  const orders = query.data?.pages.flatMap((page) => page.orders) ?? [];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Recent orders</CardTitle>
        <CardDescription>
          ListOrders is paginated with an opaque cursor; reads use HTTP GET when the transport
          allows it.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        {query.isLoading ? (
          <div className="space-y-3">
            {Array.from({ length: 3 }, (_, index) => (
              <Skeleton key={index} className="h-24 w-full" />
            ))}
          </div>
        ) : null}

        {query.error ? <ErrorNote message={parseApiError(query.error).message} /> : null}

        {!query.isLoading && !query.error && orders.length === 0 ? (
          <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed py-10 text-center">
            <PackageOpen className="size-6 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">No orders yet. Create the first one.</p>
          </div>
        ) : null}

        <div className="space-y-2">
          {orders.map((order) => (
            <button
              key={order.id}
              type="button"
              aria-pressed={selectedId === order.id}
              onClick={() => onSelect(order.id)}
              className={cn(
                "w-full rounded-lg border p-3 text-left transition-colors hover:bg-accent",
                selectedId === order.id && "border-primary bg-accent",
              )}
            >
              <div className="flex items-center justify-between gap-3">
                <span className="font-mono text-xs text-muted-foreground">
                  {order.id.slice(0, 8)}
                </span>
                <OrderStatusBadge status={order.status} />
              </div>
              <div className="mt-2 flex items-end justify-between gap-3">
                <span className="text-lg font-semibold">{formatMoney(order.totalCents)}</span>
                <span className="text-xs text-muted-foreground">
                  {formatTimestamp(order.createdAt)}
                </span>
              </div>
            </button>
          ))}
        </div>

        {query.hasNextPage ? (
          <Button
            variant="outline"
            className="w-full"
            onClick={() => void query.fetchNextPage()}
            disabled={query.isFetchingNextPage}
          >
            {query.isFetchingNextPage ? <Loader2 className="animate-spin" /> : <ChevronDown />}
            Load more ({PAGE_SIZE} per page)
          </Button>
        ) : null}
      </CardContent>
    </Card>
  );
}

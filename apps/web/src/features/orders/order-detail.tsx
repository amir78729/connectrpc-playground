import { skipToken, useQuery } from "@connectrpc/connect-query";
import { OrderService, parseApiError } from "@repo/api-client";
import { Radio, ReceiptText } from "lucide-react";
import { ErrorNote } from "@/components/error-note";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";
import { formatMoney, formatTimestamp } from "./format";
import { OrderStatusBadge } from "./order-status-badge";
import { useOrderStream } from "./use-order-stream";

export function OrderDetail({ orderId }: { orderId: string | null }) {
  const query = useQuery(OrderService.method.getOrder, orderId ? { id: orderId } : skipToken);
  const stream = useOrderStream(orderId);

  if (!orderId) {
    return (
      <Card className="justify-center">
        <CardContent className="flex flex-col items-center gap-3 py-16 text-center">
          <ReceiptText className="size-8 text-muted-foreground" />
          <div>
            <p className="font-medium">Select an order</p>
            <p className="text-sm text-muted-foreground">
              Its detail view opens a WatchOrder server stream.
            </p>
          </div>
        </CardContent>
      </Card>
    );
  }

  if (query.isLoading) {
    return (
      <Card>
        <CardHeader>
          <Skeleton className="h-6 w-40" />
          <Skeleton className="h-4 w-64" />
        </CardHeader>
        <CardContent className="space-y-4">
          <Skeleton className="h-24 w-full" />
          <Skeleton className="h-24 w-full" />
        </CardContent>
      </Card>
    );
  }

  if (query.error) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Order details</CardTitle>
        </CardHeader>
        <CardContent>
          <ErrorNote message={parseApiError(query.error).message} />
        </CardContent>
      </Card>
    );
  }

  const order = query.data?.order;
  if (!order) {
    return (
      <Card>
        <CardContent className="py-12 text-center text-sm text-muted-foreground">
          This order no longer exists.
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center justify-between gap-3">
          <CardTitle>Order details</CardTitle>
          <Badge
            variant="outline"
            className={cn(
              "gap-1.5",
              stream.connected
                ? "border-emerald-200 bg-emerald-50 text-emerald-700"
                : "text-muted-foreground",
            )}
          >
            <Radio className={cn("size-3", stream.connected && "animate-pulse")} />
            {stream.connected ? "Live" : "Stream closed"}
          </Badge>
        </div>
        <CardDescription>
          GetOrder loads the snapshot; WatchOrder pushes every status change into the same cache
          entry.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {stream.error ? <ErrorNote message={stream.error} /> : null}

        <dl className="space-y-3 text-sm">
          <div className="flex items-center justify-between gap-4 border-b pb-3">
            <dt className="text-muted-foreground">Status</dt>
            <dd>
              <OrderStatusBadge status={order.status} />
            </dd>
          </div>
          <div className="flex items-center justify-between gap-4 border-b pb-3">
            <dt className="text-muted-foreground">Total</dt>
            <dd className="text-lg font-semibold">{formatMoney(order.totalCents)}</dd>
          </div>
          <div className="flex items-center justify-between gap-4 border-b pb-3">
            <dt className="text-muted-foreground">Coupon</dt>
            <dd className="font-mono text-xs">{order.couponCode ?? "None"}</dd>
          </div>
          <div className="flex items-center justify-between gap-4 border-b pb-3">
            <dt className="text-muted-foreground">Created</dt>
            <dd>{formatTimestamp(order.createdAt)}</dd>
          </div>
          <div className="flex items-center justify-between gap-4 border-b pb-3">
            <dt className="text-muted-foreground">Updated</dt>
            <dd>{formatTimestamp(order.updatedAt)}</dd>
          </div>
          <div className="space-y-1">
            <dt className="text-muted-foreground">Order ID</dt>
            <dd className="break-all font-mono text-xs">{order.id}</dd>
          </div>
        </dl>

        <p className="rounded-md bg-muted px-3 py-2 text-xs text-muted-foreground">
          New orders move from pending to paid to shipped every six seconds so the stream has
          something to show. Timers are disabled in tests.
        </p>
      </CardContent>
    </Card>
  );
}

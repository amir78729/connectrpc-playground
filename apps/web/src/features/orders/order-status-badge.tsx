import { OrderStatus } from "@repo/api-client";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { statusLabel } from "./format";

const tone: Record<OrderStatus, string> = {
  [OrderStatus.UNSPECIFIED]: "text-muted-foreground",
  [OrderStatus.PENDING]: "border-amber-200 bg-amber-50 text-amber-800",
  [OrderStatus.PAID]: "border-blue-200 bg-blue-50 text-blue-800",
  [OrderStatus.SHIPPED]: "border-emerald-200 bg-emerald-50 text-emerald-800",
  [OrderStatus.CANCELED]: "border-rose-200 bg-rose-50 text-rose-800",
};

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  return (
    <Badge variant="outline" className={cn(tone[status] ?? "text-muted-foreground")}>
      {statusLabel(status)}
    </Badge>
  );
}

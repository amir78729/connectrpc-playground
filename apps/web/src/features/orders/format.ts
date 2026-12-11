import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { timestampDate } from "@bufbuild/protobuf/wkt";
import { OrderStatus } from "@repo/api-client";

const currency = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
});

const dateTime = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

export function formatMoney(cents: bigint): string {
  // Demo totals are small. Real money code should keep bigint until this
  // display boundary as well.
  return currency.format(Number(cents) / 100);
}

export function formatTimestamp(value: Timestamp | undefined): string {
  return value ? dateTime.format(timestampDate(value)) : "—";
}

export function statusLabel(status: OrderStatus): string {
  switch (status) {
    case OrderStatus.PENDING:
      return "Pending";
    case OrderStatus.PAID:
      return "Paid";
    case OrderStatus.SHIPPED:
      return "Shipped";
    case OrderStatus.CANCELED:
      return "Canceled";
    default:
      // Proto3 enums are open: a newer server may add a value before this
      // client is redeployed, so never assume the switch is exhaustive.
      return "Unknown";
  }
}

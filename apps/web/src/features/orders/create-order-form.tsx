import { create } from "@bufbuild/protobuf";
import { useMutation, useTransport } from "@connectrpc/connect-query";
import { GetOrderResponseSchema, OrderService, parseApiError } from "@repo/api-client";
import { useQueryClient } from "@tanstack/react-query";
import { Loader2, Plus } from "lucide-react";
import { type FormEvent, useState } from "react";
import { ErrorNote } from "@/components/error-note";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { orderQueryKey, listQueryKey } from "./queries";

/** Parse "12.34" into 1234n without floating-point rounding. */
function parseDollars(value: string): bigint | null {
  const normalized = value.trim();
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) return null;
  const [whole, fraction = ""] = normalized.split(".");
  const cents = BigInt(whole) * 100n + BigInt(fraction.padEnd(2, "0"));
  return cents > 0n ? cents : null;
}

export function CreateOrderForm({ onCreated }: { onCreated: (id: string) => void }) {
  const transport = useTransport();
  const queryClient = useQueryClient();
  const [total, setTotal] = useState("19.99");
  const [coupon, setCoupon] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);

  const mutation = useMutation(OrderService.method.placeOrder, {
    onSuccess: (response) => {
      const order = response.order;
      if (!order) return;

      // Seed the detail cache immediately, then let the list refetch. GetOrder
      // caches its response message, not the nested order.
      queryClient.setQueryData(
        orderQueryKey(transport, order.id),
        create(GetOrderResponseSchema, { order }),
      );
      void queryClient.invalidateQueries({ queryKey: listQueryKey(transport) });
      onCreated(order.id);
    },
  });

  const parsedError = mutation.error ? parseApiError(mutation.error) : null;
  const totalError =
    parsedError?.fieldErrors.total_cents ?? parsedError?.fieldErrors.totalCents ?? null;
  const couponError =
    parsedError?.fieldErrors.coupon_code ?? parsedError?.fieldErrors.couponCode ?? null;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const cents = parseDollars(total);
    if (cents === null) {
      setLocalError("Enter a positive amount with up to two decimal places.");
      return;
    }
    setLocalError(null);

    mutation.mutate({
      totalCents: cents,
      couponCode: coupon.trim() ? coupon.trim().toUpperCase() : undefined,
    });
  }

  const message = localError ?? (totalError ? null : parsedError?.message) ?? null;

  return (
    <Card>
      <CardHeader>
        <CardTitle>Create an order</CardTitle>
        <CardDescription>
          Sent as a unary PlaceOrder call. Validation runs in a server interceptor before the
          handler.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form className="space-y-4" onSubmit={submit} noValidate>
          <div className="grid gap-2">
            <Label htmlFor="total">Total (USD)</Label>
            <Input
              id="total"
              name="total"
              inputMode="decimal"
              autoComplete="off"
              value={total}
              onChange={(event) => setTotal(event.target.value)}
              aria-invalid={Boolean(totalError) || Boolean(localError)}
            />
            {totalError ? <p className="text-xs text-destructive">{totalError}</p> : null}
          </div>

          <div className="grid gap-2">
            <Label htmlFor="coupon">
              Coupon <span className="font-normal text-muted-foreground">(optional)</span>
            </Label>
            <Input
              id="coupon"
              name="coupon"
              autoComplete="off"
              placeholder="WELCOME10"
              value={coupon}
              onChange={(event) => setCoupon(event.target.value)}
              aria-invalid={Boolean(couponError)}
            />
            {couponError ? <p className="text-xs text-destructive">{couponError}</p> : null}
          </div>

          {message ? <ErrorNote message={message} /> : null}

          <Button type="submit" disabled={mutation.isPending}>
            {mutation.isPending ? <Loader2 className="animate-spin" /> : <Plus />}
            Place order
          </Button>
        </form>
      </CardContent>
    </Card>
  );
}

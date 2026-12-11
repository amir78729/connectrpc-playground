import { Waypoints } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { CreateOrderForm } from "@/features/orders/create-order-form";
import { OrderDetail } from "@/features/orders/order-detail";
import { OrdersList } from "@/features/orders/orders-list";

export default function App() {
  const [selectedId, setSelectedId] = useState<string | null>(null);

  return (
    <div className="min-h-dvh bg-muted/30">
      <header className="border-b bg-background">
        <div className="mx-auto flex max-w-6xl flex-col gap-4 px-4 py-6 sm:flex-row sm:items-end sm:justify-between">
          <div className="space-y-1">
            <div className="flex items-center gap-2">
              <Waypoints className="size-5" />
              <h1 className="text-xl font-semibold">ConnectRPC Playground</h1>
            </div>
            <p className="max-w-2xl text-sm text-muted-foreground">
              One Go server speaking Connect, gRPC, and gRPC-Web. A single Protobuf contract
              generates both the Go handlers and the TypeScript client.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Badge variant="secondary">Connect</Badge>
            <Badge variant="secondary">gRPC</Badge>
            <Badge variant="secondary">gRPC-Web</Badge>
            <Badge variant="secondary">React Query</Badge>
          </div>
        </div>
      </header>

      <main className="mx-auto grid max-w-6xl gap-6 px-4 py-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
        <div className="space-y-6">
          <CreateOrderForm onCreated={setSelectedId} />
          <OrdersList selectedId={selectedId} onSelect={setSelectedId} />
        </div>
        <OrderDetail orderId={selectedId} />
      </main>

      <footer className="mx-auto max-w-6xl px-4 pb-8 text-xs text-muted-foreground">
        Mock auth accepts <code className="font-mono">Bearer dev-token</code>. Orders live in memory
        and reset when the API restarts.
      </footer>
    </div>
  );
}

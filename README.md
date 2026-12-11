# ConnectRPC Playground

A minimal, end-to-end ConnectRPC playground: one Go server speaking **Connect**,
**gRPC**, and **gRPC-Web**, and one React app that consumes the same Protobuf
contract with generated TypeScript types.

The goal is to make the wire layer visible: edit a `.proto`, regenerate, and both
compilers immediately verify the Go handler and the React client.

## What it demonstrates

- One `connect-go` v2 server on one port, using `connecthttp.Mount` on a plain
  `net/http` mux.
- A unary create call (`PlaceOrder`), a paginated read (`ListOrders`), a
  cache-friendly read (`GetOrder` with `NO_SIDE_EFFECTS`, HTTP GET, `ETag`,
  and `304 Not Modified`), and a server stream (`WatchOrder`).
- Declarative validation with Protovalidate in a server interceptor.
- Typed error handling: safe messages, Connect codes, and structured
  `buf.validate.Violations` details decoded by the React form.
- A shared `packages/api-client` with the transport, auth interceptor, and error
  parser, consumed by the web app.
- Connect-Query + TanStack Query as the client cache, including writing server
  stream updates into the query cache.
- Focused tests: in-process Go RPC tests and Vitest tests for the shared error
  parser.

## Stack

| Area       | Choice                                                          |
| ---------- | --------------------------------------------------------------- |
| Contracts  | Protobuf + Buf (`buf.yaml`, `buf.gen.yaml`)                     |
| Backend    | Go 1.26, `connectrpc.com/connect/v2`, `connectrpc.com/validate` |
| Frontend   | React 19, Vite, Tailwind CSS v4, shadcn/ui components           |
| Data layer | `@connectrpc/connect-query` + `@tanstack/react-query`           |
| Monorepo   | pnpm workspaces + Turborepo                                     |
| Tests      | Go `connectinprocess`, Vitest                                   |

## Layout

```
.
├── contracts/orders/v1/orders.proto   # the API contract
├── apps/
│   ├── api/                           # Go service (flat, not modular monolith)
│   │   ├── cmd/api/main.go
│   │   ├── gen/                       # generated Go (committed)
│   │   └── internal/
│   │       ├── auth/                  # mock bearer-token interceptor
│   │       ├── orders/                # domain, store, service, RPC adapter
│   │       └── rpc/                   # recovery + logging interceptors
│   └── web/                           # Vite + React + shadcn/ui
│       └── src/features/orders/
├── packages/api-client/               # transport, error parser, generated TS
└── third_party/protovalidate/         # vendored schema (Apache-2.0)
```

## Quick start

### Prerequisites

- Go 1.26+
- Node.js 22+
- pnpm 10+
- [Buf CLI](https://buf.build/docs/installation)
- `protoc-gen-go` and `protoc-gen-connect-go` on `PATH`

Install the pinned Go generators:

```bash
make tools
# or:
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install connectrpc.com/connect/v2/cmd/protoc-gen-connect-go@v2.2.0
```

Make sure `$(go env GOPATH)/bin` is on your `PATH`.

### Run

```bash
pnpm install
pnpm generate   # optional: generated code is committed
pnpm dev
```

- API: <http://localhost:8080>
- Web: <http://localhost:5173>

`pnpm dev` runs Turborepo, which starts both the Go and Vite dev tasks. Root
scripts call Turbo through `scripts/turbo.mjs` so Turbo uses the same pnpm that
launched the command, even when a version manager puts another pnpm on `PATH`.

### Environment

| Variable         | Default        | Used by                                 |
| ---------------- | -------------- | --------------------------------------- |
| `PORT`           | `8080`         | Go API                                  |
| `DEV_TOKEN`      | `dev-token`    | Go API (mock auth)                      |
| `VITE_API_URL`   | current origin | Web (leave empty to use the Vite proxy) |
| `VITE_DEV_TOKEN` | `dev-token`    | Web (sent as a bearer token)            |

Copy `apps/web/.env.example` to `apps/web/.env` if you want to override the
frontend values.

## Try the API

Connect JSON unary call:

```bash
curl -sS -X POST http://localhost:8080/orders.v1.OrderService/ListOrders \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer dev-token' \
  -d '{"pageSize":2}'
```

`GetOrder` over HTTP GET (the Connect GET encoding puts the message in query
parameters):

```bash
curl -i --get http://localhost:8080/orders.v1.OrderService/GetOrder \
  --data-urlencode 'encoding=json' \
  --data-urlencode 'message={"id":"11111111-1111-4111-8111-111111111111"}' \
  -H 'Authorization: Bearer dev-token'
```

The response includes an `ETag`. Send it back as `If-None-Match` to receive
`304 Not Modified`.

gRPC on the same port (Buf supplies the schema because reflection is not
enabled):

```bash
buf curl --schema . --protocol grpc --http2-prior-knowledge \
  -H 'Authorization: Bearer dev-token' \
  -d '{"page_size":2}' \
  http://localhost:8080/orders.v1.OrderService/ListOrders
```

Server streaming with the Connect protocol:

```bash
buf curl --schema . --protocol connect \
  -H 'Authorization: Bearer dev-token' \
  -d '{"id":"11111111-1111-4111-8111-111111111111"}' \
  http://localhost:8080/orders.v1.OrderService/WatchOrder
```

## How it fits together

### Contracts are the source of truth

`contracts/orders/v1/orders.proto` defines the service, messages, validation
rules, and `NO_SIDE_EFFECTS` idempotency levels. `pnpm generate` runs two Buf
passes:

1. Go messages and Connect bindings into `apps/api/gen`.
2. TypeScript messages and service descriptors into
   `packages/api-client/src/gen`.

The Protovalidate annotations are vendored under `third_party/protovalidate` so
generation does not require Buf Schema Registry access. Go generation emits only
the contracts module. The TypeScript pass includes the imported Protovalidate
schema so `ViolationsSchema` resolves inside the client package.

Generated code is committed. Re-run `pnpm generate` after changing a `.proto`,
and `pnpm test` / `pnpm typecheck` will catch mismatches.

### Go: a thin RPC edge over plain domain code

`apps/api/internal/orders/handler.go` is the only orders file that imports
generated Protobuf types and Connect. It translates wire messages into the plain
Go `Service` and maps domain errors to Connect codes.

`cmd/api/main.go` wires the pieces:

```
Recovery → Logging → Auth → Protovalidate → handler
```

The server enables h2c so gRPC works without TLS locally, sets compression and
read limits, uses `BaseContext` for shutdown cancellation, and does not set
`ReadTimeout`/`WriteTimeout` because streams are long-lived.

### React: transport once, cache everywhere

`packages/api-client/src/transport.ts` creates one JSON transport with a bearer
token header. The web app provides it through `TransportProvider` and uses
`Service.method.*` descriptors directly in Connect-Query hooks.

`WatchOrder` is not a separate state store: each pushed order is written into
the `GetOrder` cache entry with `createConnectQueryKey`, so the detail view
updates without polling.

### Errors

The server returns safe messages and attaches the internal cause only for logs.
The error parser in `packages/api-client/src/errors.ts` turns Protovalidate
details into `fieldErrors` keyed by Protobuf field name, which the form renders
next to each input.

## Testing and checks

```bash
pnpm test        # Go in-process RPC tests + Vitest error-parser tests
pnpm typecheck   # tsc for both TS packages + go vet
pnpm build       # Go binary + Vite production build
pnpm lint:proto  # Buf lint on contracts only
```

## Intentional limitations

This is a playground, not a production template.

- Orders are stored in memory and reset on restart.
- Auth is a single mock bearer token; there is no JWT, refresh, or user table.
- New orders advance pending → paid → shipped on a timer to exercise the stream.
- No CORS middleware: local development uses the Vite proxy. Set `VITE_API_URL`
  only if you add CORS to the server.
- No gRPC reflection, OpenTelemetry, uploads, or webhooks.
- The ETag comparison accepts one exact validator, not the full
  `If-None-Match` grammar.

## License

MIT. The vendored Protovalidate schema is Apache-2.0; see
`third_party/protovalidate/LICENSE`.

package orders_test

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connectinprocess"
	"connectrpc.com/validate"

	ordersv1 "github.com/amir78729/connectrpc-playground/apps/api/gen/orders/v1"
	"github.com/amir78729/connectrpc-playground/apps/api/gen/orders/v1/ordersv1connect"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/auth"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/orders"
)

func newTestClient(t *testing.T) ordersv1connect.OrderServiceClient {
	t.Helper()

	store := orders.NewStore()
	orders.SeedDemo(store, "user_demo")
	service := orders.NewService(store, nil, false) // no demo timers in tests

	server := connect.NewServer(
		auth.Interceptor("test-token", "user_demo"),
		validate.NewServerInterceptor(),
	)
	ordersv1connect.RegisterOrderServiceHandler(server, orders.NewHandler(service, nil))

	return ordersv1connect.NewOrderServiceClient(connect.NewClient(connectinprocess.New(server)))
}

func authedContext() context.Context {
	ctx, info := connect.NewClientContext(context.Background())
	info.RequestHeader().Set("Authorization", "Bearer test-token")
	return ctx
}

func TestPlaceAndGetOrder(t *testing.T) {
	client := newTestClient(t)
	ctx := authedContext()

	placed, err := client.PlaceOrder(ctx, &ordersv1.PlaceOrderRequest{TotalCents: 2500})
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if placed.GetOrder().GetStatus() != ordersv1.OrderStatus_ORDER_STATUS_PENDING {
		t.Fatalf("status = %v, want PENDING", placed.GetOrder().GetStatus())
	}

	got, err := client.GetOrder(ctx, &ordersv1.GetOrderRequest{Id: placed.GetOrder().GetId()})
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if got.GetOrder().GetTotalCents() != 2500 {
		t.Fatalf("total = %d, want 2500", got.GetOrder().GetTotalCents())
	}
}

func TestListOrdersPagination(t *testing.T) {
	client := newTestClient(t)
	ctx := authedContext()

	first, err := client.ListOrders(ctx, &ordersv1.ListOrdersRequest{PageSize: 2})
	if err != nil {
		t.Fatalf("ListOrders first page: %v", err)
	}
	if len(first.GetOrders()) != 2 || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %d orders, next = %q; want 2 and a token",
			len(first.GetOrders()), first.GetNextPageToken())
	}

	second, err := client.ListOrders(ctx, &ordersv1.ListOrdersRequest{
		PageSize:  2,
		PageToken: first.GetNextPageToken(),
	})
	if err != nil {
		t.Fatalf("ListOrders second page: %v", err)
	}
	if len(second.GetOrders()) != 1 || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %d orders, next = %q; want 1 and no token",
			len(second.GetOrders()), second.GetNextPageToken())
	}
}

func TestWatchOrderSendsInitialState(t *testing.T) {
	client := newTestClient(t)
	ctx := authedContext()

	stream, err := client.WatchOrder(ctx, &ordersv1.WatchOrderRequest{
		Id: "11111111-1111-4111-8111-111111111111",
	})
	if err != nil {
		t.Fatalf("WatchOrder: %v", err)
	}
	defer func() { _ = stream.Close() }()

	message, err := stream.Receive()
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if message.GetOrder().GetStatus() != ordersv1.OrderStatus_ORDER_STATUS_PAID {
		t.Fatalf("status = %v, want PAID", message.GetOrder().GetStatus())
	}
}

func TestMissingTokenIsUnauthenticated(t *testing.T) {
	client := newTestClient(t)

	_, err := client.ListOrders(context.Background(), &ordersv1.ListOrdersRequest{PageSize: 20})
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("code = %v, want Unauthenticated", connect.CodeOf(err))
	}
}

func TestProtovalidateRejectsInvalidTotal(t *testing.T) {
	client := newTestClient(t)

	_, err := client.PlaceOrder(authedContext(), &ordersv1.PlaceOrderRequest{TotalCents: 0})
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", connect.CodeOf(err))
	}

	var connectErr *connect.Error
	if !errors.As(err, &connectErr) {
		t.Fatalf("error is %T, want *connect.Error", err)
	}
	if len(connectErr.Details()) == 0 || connectErr.Details()[0].Type != "buf.validate.Violations" {
		t.Fatalf("details = %+v, want a buf.validate.Violations detail", connectErr.Details())
	}
}

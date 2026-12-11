package orders

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/protobuf/types/known/timestamppb"

	ordersv1 "github.com/amir78729/connectrpc-playground/apps/api/gen/orders/v1"
	"github.com/amir78729/connectrpc-playground/apps/api/gen/orders/v1/ordersv1connect"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/auth"
)

// Handler is the only file in this package that imports generated Protobuf
// code. It translates between wire messages and the plain Go Service.
type Handler struct {
	ordersv1connect.UnimplementedOrderServiceHandler
	svc    *Service
	logger *slog.Logger
}

// NewHandler adapts a Service onto the generated Connect handler interface.
func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{svc: svc, logger: logger}
}

// PlaceOrder creates an order for the authenticated user.
func (h *Handler) PlaceOrder(ctx context.Context, req *ordersv1.PlaceOrderRequest) (*ordersv1.PlaceOrderResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, "missing user")
	}

	var coupon *string
	if req.CouponCode != nil {
		trimmed := strings.TrimSpace(*req.CouponCode)
		if trimmed != "" {
			coupon = &trimmed
		}
	}

	order, err := h.svc.Place(userID, req.TotalCents, coupon)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &ordersv1.PlaceOrderResponse{Order: toProto(order)}, nil
}

// GetOrder is marked NO_SIDE_EFFECTS in the schema, so browser clients may
// issue it as HTTP GET. When they do, we add an ETag and answer revalidation
// with 304.
func (h *Handler) GetOrder(ctx context.Context, req *ordersv1.GetOrderRequest) (*ordersv1.GetOrderResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, "missing user")
	}

	order, err := h.svc.Get(userID, req.Id)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}

	if info, ok := connect.CallInfoForServerContext(ctx); ok {
		if httpInfo, ok := connecthttp.ServerInfoForContext(ctx); ok && httpInfo.HTTPMethod() == http.MethodGet {
			etag := orderETag(order)
			info.ResponseHeader().Set("ETag", etag)
			info.ResponseHeader().Set("Cache-Control", "private, max-age=0, must-revalidate")
			// This playground compares one exact ETag; production code should
			// parse the full If-None-Match list and weak validators.
			if info.RequestHeader().Get("If-None-Match") == etag {
				return nil, connecthttp.NewNotModifiedError()
			}
		}
	}

	return &ordersv1.GetOrderResponse{Order: toProto(order)}, nil
}

// ListOrders returns one page of orders using an opaque cursor.
func (h *Handler) ListOrders(ctx context.Context, req *ordersv1.ListOrdersRequest) (*ordersv1.ListOrdersResponse, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, "missing user")
	}

	orders, nextToken, err := h.svc.List(userID, int(req.PageSize), req.PageToken)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}

	response := &ordersv1.ListOrdersResponse{
		Orders:        make([]*ordersv1.Order, 0, len(orders)),
		NextPageToken: nextToken,
	}
	for _, order := range orders {
		response.Orders = append(response.Orders, toProto(order))
	}
	return response, nil
}

// WatchOrder sends the current order first, then every update until the client
// disconnects.
func (h *Handler) WatchOrder(ctx context.Context, req *ordersv1.WatchOrderRequest, stream ordersv1connect.OrderServiceWatchOrderServerStream) error {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return connect.NewError(connect.CodeUnauthenticated, "missing user")
	}

	initial, updates, cancel, err := h.svc.Watch(userID, req.Id)
	if err != nil {
		return h.mapError(ctx, err)
	}
	defer cancel()

	if err := stream.Send(&ordersv1.WatchOrderResponse{Order: toProto(initial)}); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case order := <-updates:
			if err := stream.Send(&ordersv1.WatchOrderResponse{Order: toProto(order)}); err != nil {
				return err
			}
		}
	}
}

// mapError keeps wire messages safe while preserving the internal cause for
// logs and errors.Is checks.
func (h *Handler) mapError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return connect.NewError(connect.CodeNotFound, "order not found")
	case errors.Is(err, ErrInvalidPageToken):
		return connect.NewError(connect.CodeInvalidArgument, "invalid page token")
	default:
		h.logger.ErrorContext(ctx, "orders request failed", "err", err)
		return connect.NewError(connect.CodeInternal, "internal error").WithCause(err)
	}
}

func orderETag(order Order) string {
	return fmt.Sprintf("\"%s-%d\"", order.ID, order.UpdatedAt.UnixNano())
}

func toProto(order Order) *ordersv1.Order {
	return &ordersv1.Order{
		Id:         order.ID,
		UserId:     order.UserID,
		TotalCents: order.TotalCents,
		Status:     statusToProto(order.Status),
		CouponCode: order.CouponCode,
		CreatedAt:  timestamppb.New(order.CreatedAt),
		UpdatedAt:  timestamppb.New(order.UpdatedAt),
	}
}

func statusToProto(status Status) ordersv1.OrderStatus {
	switch status {
	case StatusPending:
		return ordersv1.OrderStatus_ORDER_STATUS_PENDING
	case StatusPaid:
		return ordersv1.OrderStatus_ORDER_STATUS_PAID
	case StatusShipped:
		return ordersv1.OrderStatus_ORDER_STATUS_SHIPPED
	case StatusCanceled:
		return ordersv1.OrderStatus_ORDER_STATUS_CANCELED
	default:
		return ordersv1.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}

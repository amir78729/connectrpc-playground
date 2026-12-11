// Package orders owns the order domain and its ConnectRPC adapter.
//
// The domain model in this package is deliberately plain Go: only handler.go
// imports generated Protobuf types and connectrpc.com/connect. That keeps the
// wire format replaceable without touching business logic.
package orders

import (
	"errors"
	"time"
)

// Status is the domain representation of an order's lifecycle.
type Status int32

const (
	StatusUnspecified Status = iota
	StatusPending
	StatusPaid
	StatusShipped
	StatusCanceled
)

// Order is the domain model. It intentionally uses time.Time and Go types
// instead of Protobuf messages.
type Order struct {
	ID         string
	UserID     string
	TotalCents int64
	Status     Status
	// CouponCode is nil when no coupon was supplied. A pointer distinguishes
	// "absent" from "present but empty".
	CouponCode *string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Domain errors. The RPC adapter translates these into Connect error codes.
var (
	ErrNotFound         = errors.New("order not found")
	ErrInvalidPageToken = errors.New("invalid page token")
)

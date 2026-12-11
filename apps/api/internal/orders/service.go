package orders

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

// Service contains business rules and knows nothing about ConnectRPC or
// Protobuf. Handlers call it with plain Go values.
type Service struct {
	store       *Store
	logger      *slog.Logger
	autoAdvance bool
}

// NewService builds the service. autoAdvance enables a small demo timer that
// moves new orders from pending to paid to shipped, so the UI has a reason to
// keep a server stream open. Turn it off in tests.
func NewService(store *Store, logger *slog.Logger, autoAdvance bool) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{store: store, logger: logger, autoAdvance: autoAdvance}
}

// Place creates a pending order for the authenticated user.
func (s *Service) Place(userID string, totalCents int64, coupon *string) (Order, error) {
	now := time.Now().UTC()
	order := Order{
		ID:         newOrderID(),
		UserID:     userID,
		TotalCents: totalCents,
		Status:     StatusPending,
		CouponCode: coupon,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.store.Create(order)
	if s.autoAdvance {
		s.scheduleDemoLifecycle(order.ID)
	}
	return order, nil
}

// Get returns one order belonging to userID.
func (s *Service) Get(userID, id string) (Order, error) {
	return s.store.Get(id, userID)
}

// List returns a page and an opaque cursor for the next page.
func (s *Service) List(userID string, pageSize int, pageToken string) ([]Order, string, error) {
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	offset := 0
	if pageToken != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(pageToken)
		if err != nil {
			return nil, "", ErrInvalidPageToken
		}
		offset, err = strconv.Atoi(string(decoded))
		if err != nil || offset < 0 {
			return nil, "", ErrInvalidPageToken
		}
	}

	orders, hasMore := s.store.List(userID, offset, pageSize)
	next := ""
	if hasMore {
		next = base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset + len(orders))))
	}
	return orders, next, nil
}

// Watch subscribes to one order. The initial value is returned separately so
// the stream can send it immediately without a gap.
func (s *Service) Watch(userID, id string) (Order, <-chan Order, func(), error) {
	return s.store.Watch(id, userID)
}

func (s *Service) scheduleDemoLifecycle(id string) {
	go func() {
		time.Sleep(6 * time.Second)
		s.transition(id, StatusPending, StatusPaid)
		time.Sleep(6 * time.Second)
		s.transition(id, StatusPaid, StatusShipped)
	}()
}

func (s *Service) transition(id string, from, to Status) {
	_, err := s.store.Update(id, func(order *Order) error {
		if order.Status != from {
			return fmt.Errorf("order %s is %d, not %d", id, order.Status, from)
		}
		order.Status = to
		order.UpdatedAt = time.Now().UTC()
		return nil
	})
	if err != nil {
		s.logger.Warn("demo transition skipped", "order_id", id, "err", err)
	}
}

// newOrderID returns a random UUIDv4 string. The UUID shape matters because
// the Protobuf schema validates GetOrder and WatchOrder IDs as UUIDs.
func newOrderID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

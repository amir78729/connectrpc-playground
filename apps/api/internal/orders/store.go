package orders

import (
	"sync"
	"time"
)

// Store is an in-memory repository. A real service would swap this for SQL
// while keeping the same method contracts.
type Store struct {
	mu   sync.RWMutex
	byID map[string]Order
	ids  []string
	subs map[string]map[chan Order]struct{}
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{
		byID: make(map[string]Order),
		subs: make(map[string]map[chan Order]struct{}),
	}
}

// Create inserts an order. The caller owns ID and timestamps.
func (s *Store) Create(order Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[order.ID] = order
	s.ids = append(s.ids, order.ID)
}

// Get returns an order only when it belongs to userID. Returning ErrNotFound
// for someone else's order avoids leaking which IDs exist.
func (s *Store) Get(id, userID string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	order, ok := s.byID[id]
	if !ok || order.UserID != userID {
		return Order{}, ErrNotFound
	}
	return order, nil
}

// List returns a page of the user's orders, newest first. The boolean reports
// whether another page exists.
func (s *Store) List(userID string, offset, limit int) ([]Order, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]Order, 0, limit)
	skipped := 0
	for i := len(s.ids) - 1; i >= 0; i-- {
		order := s.byID[s.ids[i]]
		if order.UserID != userID {
			continue
		}
		if skipped < offset {
			skipped++
			continue
		}
		orders = append(orders, order)
		if len(orders) == limit+1 {
			return orders[:limit], true
		}
	}
	return orders, false
}

// Update applies mutate to one order, publishes the new value to watchers, and
// returns it. The returned value is copied before the lock is released so
// readers never share mutable state.
func (s *Store) Update(id string, mutate func(*Order) error) (Order, error) {
	s.mu.Lock()
	order, ok := s.byID[id]
	if !ok {
		s.mu.Unlock()
		return Order{}, ErrNotFound
	}
	if err := mutate(&order); err != nil {
		s.mu.Unlock()
		return Order{}, err
	}
	s.byID[id] = order

	watchers := make([]chan Order, 0, len(s.subs[id]))
	for ch := range s.subs[id] {
		watchers = append(watchers, ch)
	}
	s.mu.Unlock()

	for _, ch := range watchers {
		select {
		case ch <- order:
		default:
			// A slow watcher misses updates instead of blocking the writer.
			// The next update (or a re-subscribe) will resynchronize it.
		}
	}
	return order, nil
}

// Watch returns the current order and a channel of future updates. The caller
// must call cancel when it stops reading.
func (s *Store) Watch(id, userID string) (Order, <-chan Order, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, ok := s.byID[id]
	if !ok || order.UserID != userID {
		return Order{}, nil, nil, ErrNotFound
	}

	ch := make(chan Order, 8)
	if s.subs[id] == nil {
		s.subs[id] = make(map[chan Order]struct{})
	}
	s.subs[id][ch] = struct{}{}

	cancel := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.subs[id], ch)
		if len(s.subs[id]) == 0 {
			delete(s.subs, id)
		}
	}
	return order, ch, cancel, nil
}

// SeedDemo inserts a few deterministic-looking orders for the current user.
func SeedDemo(store *Store, userID string) {
	now := time.Now().UTC()
	coupon := "WELCOME10"

	store.Create(Order{
		ID:         "11111111-1111-4111-8111-111111111111",
		UserID:     userID,
		TotalCents: 4999,
		Status:     StatusPaid,
		CouponCode: &coupon,
		CreatedAt:  now.Add(-2 * time.Hour),
		UpdatedAt:  now.Add(-90 * time.Minute),
	})
	store.Create(Order{
		ID:         "22222222-2222-4222-8222-222222222222",
		UserID:     userID,
		TotalCents: 12900,
		Status:     StatusShipped,
		CreatedAt:  now.Add(-24 * time.Hour),
		UpdatedAt:  now.Add(-20 * time.Hour),
	})
	store.Create(Order{
		ID:         "33333333-3333-4333-8333-333333333333",
		UserID:     userID,
		TotalCents: 2599,
		Status:     StatusPending,
		CreatedAt:  now.Add(-10 * time.Minute),
		UpdatedAt:  now.Add(-10 * time.Minute),
	})
}

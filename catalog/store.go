package catalog

import (
	"example.com/go42/invoice"
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	items map[string]invoice.InvoiceRow
}

func New() *Store { return &Store{items: make(map[string]invoice.InvoiceRow)} }

func (s *Store) Save(e invoice.InvoiceRow) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (invoice.InvoiceRow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}

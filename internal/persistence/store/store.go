// Package store provides an in-memory store for data that is safe for concurrent use
package store

import (
	"errors"
	"sync"
)

type Store[T any] interface {
	Add(item T) int
	Get(id int) (T, error)
	// TODO: This should support
	// some type of paging...
	// preferably it is abstracted
	// from the caller like with
	// an iterable in JS or enumerable
	// C#
	GetAll() []T
	Replace(id int, item T) error
	Remove(id int) error
}

type inMemoryStore[T any] struct {
	counter int
	items   map[int]T
	lock    sync.RWMutex
}

func NewMemoryStore[T any]() Store[T] {
	return &inMemoryStore[T]{
		items: map[int]T{},
	}
}

func (s *inMemoryStore[T]) Add(item T) int {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.counter++
	s.items[s.counter] = item
	return s.counter
}

func (s *inMemoryStore[T]) Get(id int) (T, error) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	item, present := s.items[id]

	if present == false {
		return item, errors.New("item not found")
	}

	return item, nil
}

func (s *inMemoryStore[T]) Replace(id int, item T) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	_, present := s.items[id]

	if present == false {
		return errors.New("item not found")
	}

	s.items[id] = item

	return nil
}

func (s *inMemoryStore[T]) Remove(id int) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	_, present := s.items[id]

	if present == false {
		return errors.New("item not found")
	}

	delete(s.items, id)

	return nil
}

func (s *inMemoryStore[T]) GetAll() []T {
	s.lock.RLock()
	defer s.lock.RUnlock()

	items := []T{}

	for _, item := range s.items {
		items = append(items, item)
	}

	return items
}

package notes

import (
	"slices"
	"sync"
	"time"
)

const perUserLimit = 100

type Note struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu     sync.Mutex
	nextID int
	byUser map[string][]Note
}

func NewStore() *Store {
	return &Store{byUser: map[string][]Note{}}
}

func (s *Store) List(owner string) []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append(make([]Note, 0, len(s.byUser[owner])), s.byUser[owner]...)
	slices.Reverse(out)
	return out
}

func (s *Store) Add(owner, text string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	n := Note{ID: s.nextID, Text: text, CreatedAt: time.Now()}
	list := append(s.byUser[owner], n)
	if len(list) > perUserLimit {
		list = list[len(list)-perUserLimit:]
	}
	s.byUser[owner] = list
	return n
}

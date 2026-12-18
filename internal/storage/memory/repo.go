package memory

import (
	"errors"
	"sync"
	"uuid"

	"github.com/AndrewCiocoiu/freezer-manager/internal/freezer"
)

var ErrFreezerNotFound = errors.New("freezer with given id not found")

type Repo struct {
	mu       sync.RWMutex
	freezers map[uuid.UUID]*freezer.Freezer
}

func NewRepo() *Repo {
	return &Repo{freezers: make(map[uuid.UUID]*freezer.Freezer)}
}

func (r *Repo) Get(id uuid.UUID) (*freezer.Freezer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	f, ok := r.freezers[id]
	if !ok {
		return nil, ErrFreezerNotFound
	}

	return f, nil
}

func (r *Repo) Save(f *freezer.Freezer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.freezers[f.ID()] = f
	return nil
}

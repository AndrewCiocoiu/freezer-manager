package service

import (
	"fmt"
	"uuid"

	"github.com/AndrewCiocoiu/freezer-manager/internal/freezer"
)

type Repository interface {
	Get(uuid uuid.UUID) (*freezer.Freezer, error)
	Save(f *freezer.Freezer) error
}

type FreezerService struct {
	repo Repository
}

func NewFreezerService(repo Repository) *FreezerService {
	return &FreezerService{repo: repo}
}

func (s *FreezerService) CreateFreezer(width, depth, height int) (uuid.UUID, error) {
	f, err := freezer.NewFreezer(width, depth, height)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%v", err)
	}

	id := f.ID()

	if err := s.repo.Save(f); err != nil {
		return uuid.UUID{}, fmt.Errorf("save freezer: %v", err)
	}

	return id, nil

}

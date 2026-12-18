package service

import (
	"fmt"
	"time"
	"uuid"

	"github.com/AndrewCiocoiu/freezer-manager/internal/freezer"
)

type Repository interface {
	Get(uuid uuid.UUID) (*freezer.Freezer, error)
	Save(f *freezer.Freezer) error
}

type EventLog interface {
	Append(e Event) error
}

type FreezerService struct {
	repo     Repository
	eventLog EventLog
}

func NewFreezerService(repo Repository, eventLog EventLog) *FreezerService {
	return &FreezerService{repo: repo, eventLog: eventLog}
}

func (s *FreezerService) CreateFreezer(width, depth, height int) (uuid.UUID, error) {

	f, err := freezer.NewFreezer(width, depth, height)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%v", err)
	}

	id := f.ID()

	payload := FreezerCreated{Width: width, Depth: depth, Height: height}
	e := Event{FreezerID: id, Payload: payload, Timestamp: time.Now(), Type: "FreezerCreated"}

	err = s.eventLog.Append(e)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("write FreezerCreate to event log: %v", err)
	}

	if err := s.repo.Save(f); err != nil {
		return uuid.UUID{}, fmt.Errorf("save freezer: %v", err)
	}

	return id, nil

}

func (s *FreezerService) AddOccupant(freezerID uuid.UUID, name string) (uuid.UUID, error) {
	f, err := s.repo.Get(freezerID)
	if err != nil {
		return uuid.UUID{}, err
	}

	occupantID, err := f.AddOccupant(name)
	if err != nil {
		return uuid.UUID{}, err
	}

	payload := OccupantAdded{OccupantID: occupantID, OccupantName: name}
	e := Event{Type: "OccupantAdded", Timestamp: time.Now(), Payload: payload, FreezerID: f.ID()}

	err = s.eventLog.Append(e)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("write AddOccupant to event log: %v", err)
	}

	if err := s.repo.Save(f); err != nil {
		return uuid.UUID{}, fmt.Errorf("save freezer: %v", err)
	}

	return occupantID, nil
}

func (s *FreezerService) AddItem(freezerID, occupantID uuid.UUID, itemName string, height, depth, width int) (uuid.UUID, error) {
	f, err := s.repo.Get(freezerID)
	if err != nil {
		return uuid.UUID{}, err
	}

	itemID, err := f.AddItem(itemName, width, depth, height, occupantID)
	if err != nil {
		return uuid.UUID{}, err
	}

	item, err := f.ItemByID(itemID)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("error finding item after creation in AddItem(): %v", err)
	}

	payload := ItemAdded{Height: height, Depth: depth, Width: width, ExpiryDate: item.ExpiryDate(), ItemID: itemID, Name: itemName, OwnerID: occupantID}
	e := Event{Type: "ItemAdded", Timestamp: time.Now(), Payload: payload, FreezerID: f.ID()}

	err = s.eventLog.Append(e)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("write AddOccupant to event log: %v", err)
	}

	if err := s.repo.Save(f); err != nil {
		return uuid.UUID{}, fmt.Errorf("save freezer: %v", err)
	}

	return itemID, nil
}

func (s *FreezerService) RemoveItem(freezerID, itemID uuid.UUID) (freezer.Item, error) {
	f, err := s.repo.Get(freezerID)
	if err != nil {
		return freezer.Item{}, err
	}

	item, err := f.RemoveItem(itemID)
	if err != nil {
		return freezer.Item{}, err
	}

	payload := ItemRemoved{ItemID: itemID}
	e := Event{FreezerID: f.ID(), Timestamp: time.Now(), Payload: payload, Type: "ItemRemoved"}

	err = s.eventLog.Append(e)
	if err != nil {
		return freezer.Item{}, fmt.Errorf("write RemoveItem to event log: %v", err)
	}

	if err := s.repo.Save(f); err != nil {
		return freezer.Item{}, fmt.Errorf("save freezer: %v", err)
	}

	return item, nil
}

func (s *FreezerService) ItemsToRemove(freezerID uuid.UUID) ([]freezer.Item, error) {
	f, err := s.repo.Get(freezerID)

	if err != nil {
		return []freezer.Item{}, err
	}

	return f.ShouldBeRemoved(), nil
}

func (s *FreezerService) SearchItems(freezerID uuid.UUID, searchTerm string) ([]freezer.Item, error) {
	f, err := s.repo.Get(freezerID)

	if err != nil {
		return []freezer.Item{}, err
	}

	return f.SearchItems(searchTerm), nil
}

func (s *FreezerService) OccupantItems(freezerID, occupantID uuid.UUID) ([]freezer.Item, error) {
	f, err := s.repo.Get(freezerID)

	if err != nil {
		return []freezer.Item{}, err
	}

	items, err := f.ItemsOfOccupant(occupantID)
	if err != nil {
		return []freezer.Item{}, err
	}

	return items, nil
}

func (s *FreezerService) FreezerString(freezerID uuid.UUID) (string, error) {
	f, err := s.repo.Get(freezerID)

	if err != nil {
		return "", err
	}

	return f.String(), nil
}

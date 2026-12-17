package freezer

import (
	"slices"
	"testing"
	"time"
	"uuid"
)

func TestRemoveItem_ValidItem(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	itemID, err := f.AddItem("Test", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	got, err := f.RemoveItem(itemID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := itemID

	if got.id != want {
		t.Errorf("RemoveItem(id) = %v; want %v", got.id.String(), want)
	}

	if gotCount := f.NrOfItems(); gotCount != 0 {
		t.Errorf("NrOfItems() on freezer after remove = %d; want 0", gotCount)
	}

	owner, err := got.Owner()
	if err != nil {
		t.Fatalf("Owner() unexpected error: %v", err)
	}

	if gotCount := owner.NrOfItems(); gotCount != 0 {
		t.Errorf("NrOfItems()on owner after remove = %d; want 0", gotCount)
	}

}

func TestRemoveItem_NotFound(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	_, err = f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.RemoveItem(uuid.NewV4())
	if err == nil {
		t.Fatalf("RemoveItem(\"does not exist\") expected error, got nil")
	}

}

func TestShouldBeRemoved_Expired(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	currentTime := time.Date(1999, 1, 1, 1, 1, 1, 1, time.UTC)
	f.now = func() time.Time { return currentTime }

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	itemID, err := f.AddItem("ExpiredItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	currentTime = time.Now()

	got, err := f.ShouldBeRemoved()
	if err != nil {
		t.Fatalf("ShouldBeRemoved() unexpected error: %v", err)
	}

	want := []uuid.UUID{itemID}

	if !slices.Equal(got, want) {
		t.Errorf("ShouldBeRemoved() expected: %v; got: %v", want, got)
	}

}

func TestShouldBeRemoved_NotExpired(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("ExpiredItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	got, err := f.ShouldBeRemoved()
	if err != nil {
		t.Fatalf("ShouldBeRemoved() with item that should be removed unexpected error: %v", err)
	}

	want := []uuid.UUID{}

	if !slices.Equal(got, want) {
		t.Errorf("ShouldBeRemoved() with item that shouldn't be removed expected: %v; got: %v", want, got)
	}

}

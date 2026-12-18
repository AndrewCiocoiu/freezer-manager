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
		t.Fatalf("RemoveItem(randomUUID) expected error, got nil")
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

	_, err = f.AddItem("ExpiredItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	currentTime = time.Now()

	got := f.ShouldBeRemoved()
	want := []Item{f.items[0]}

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

	_, err = f.AddItem("NotExpiredItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	got := f.ShouldBeRemoved()

	want := []Item{}

	if !slices.Equal(got, want) {
		t.Errorf("ShouldBeRemoved() with item that shouldn't be removed expected: %v; got: %v", want, got)
	}

}

func TestItemByID_ValidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	itemID, err := f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := f.items[1]
	got, err := f.ItemByID(itemID)

	if err != nil {
		t.Fatalf("ItemByID(correctID) unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("ItemById(correctId) - expected: %v; got: %v", want, got)
	}

}

func TestItemByID_InvalidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.ItemByID(uuid.NewV4())

	if err == nil {
		t.Errorf("ItemByID(randomUUUD) expected error, got err == nil")
	}
}

func TestOccupantByID_ValidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	_, err = f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test32")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	want := f.occupants[1]
	got, err := f.OccupantByID(occupantID)

	if err != nil {
		t.Fatalf("OccupantByID(correctID) unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("OccupantById(correctId) - expected: %v; got: %v", want, got)
	}
}

func TestOccupantByID_InvalidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	_, err = f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddOccupant("Test32")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.OccupantByID(uuid.NewV4())

	if err == nil {
		t.Errorf("OccupantByID(randomUUUD) expected error, got err == nil")
	}

}

func TestItemsOfOccupant_ValidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := f.Items()
	got, err := f.ItemsOfOccupant(occupantID)
	if err != nil {
		t.Fatalf("ItemsOfOccupant(correctID) unexpected error: %v", err)
	}

	if !slices.Equal(want, got) {
		t.Errorf("ItemsOfOccupant(correctId) - expected: %v; got: %v", want, got)
	}
}

func TestItemsOfOccupant_InvalidID(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.ItemsOfOccupant(uuid.NewV4())

	if err == nil {
		t.Errorf("ItemsOfOccupant(randomUUUD) expected error, got err == nil")
	}
}

func TestSearchItems_ValidStr(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("bow", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := f.items[:2]
	got := f.SearchItems("andom")

	if !slices.Equal(got, want) {
		t.Errorf("SearchItems(andom) - expected: %v; got: %v", want, got)
	}

}

func TestSearchItems_InvalidStr(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	occupantID, err := f.AddOccupant("Test")
	if err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem2", 3, 3, 3, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("RandomItem", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	_, err = f.AddItem("bow", 2, 2, 2, occupantID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := []Item{}
	got := f.SearchItems("cachy")

	if !slices.Equal(got, want) {
		t.Errorf("SearchItems(cachy) - expected: %v; got: %v", want, got)
	}

}

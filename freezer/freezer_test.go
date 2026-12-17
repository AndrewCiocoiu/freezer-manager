package freezer

import "testing"

func TestRemoveItem_ValidItem(t *testing.T) {
	f, err := NewFreezer(10, 10, 10)
	if err != nil {
		t.Fatalf("New(10, 10, 10) unexpected error: %v", err)
	}

	if _, err := f.AddOccupant("Test"); err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	itemID, err := f.AddItem("Test", 2, 2, 2, "Test")
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	got, err := f.RemoveItem(itemID)
	if err != nil {
		t.Fatalf("AddItem() unexpected error: %v", err)
	}

	want := itemID

	if got.id.String() != want {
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

	if _, err := f.AddOccupant("Test"); err != nil {
		t.Fatalf("AddOccupant() unexpected error: %v", err)
	}

	_, err = f.RemoveItem("some random id")
	if err == nil {
		t.Fatalf("RemoveItem(\"does not exist\") expected error, got nil")
	}

}

package freezer

import "testing"

func TestRemoveItem(t *testing.T) {
	f, err := New(10, 10, 10)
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

	want := itemID

	if got.id.String() != want {
		t.Errorf("RemoveItem(id) = %v; want %v", got, want)
	}

	if gotCount := f.NrOfItems(); gotCount != 0 {
		t.Errorf("NrOfItems() after remove = %d; want 0", gotCount)
	}

}

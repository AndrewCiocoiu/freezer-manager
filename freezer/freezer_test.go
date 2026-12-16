package freezer

import "testing"

func TestDeleteItem(t *testing.T) {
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

	got := f.RemoveItem(itemID)
	want := itemID

	if got != want {
		t.Errorf("RemoveItem(id) = %v; want %v", got, want)
	}

	if gotCount := f.NrOfItems(); gotCount != 0 {
		t.Errorf("NrOfTime() after remove = %d; want 0", gotCount)
	}

}

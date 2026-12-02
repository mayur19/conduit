package xcheck

import "testing"

// TestReferenceCoversCorpus makes sure the reference interpreter can
// evaluate every corpus item, so the cross-check only ever waits on the
// engine.
func TestReferenceCoversCorpus(t *testing.T) {
	for _, it := range Items(Seed, Count) {
		if _, err := Reference(it); err != nil {
			t.Fatal(err)
		}
	}
}

func TestItemsAreDeterministic(t *testing.T) {
	a, b := Items(Seed, 50), Items(Seed, 50)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("item %d differs", i)
		}
	}
}

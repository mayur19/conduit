package bench

import "testing"

func TestBudgetsLoad(t *testing.T) {
	bs, err := Load("../../bench/budgets.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(bs) < 12 {
		t.Fatalf("only %d budgets", len(bs))
	}
	seen := map[string]bool{}
	for _, b := range bs {
		if seen[b.ID] {
			t.Fatalf("duplicate id %s", b.ID)
		}
		seen[b.ID] = true
		if b.Target <= 0 || b.Scale == "" {
			t.Fatalf("%s: target and scale are required", b.ID)
		}
	}
}

func TestNotEligibleNeverMeets(t *testing.T) {
	measures["test_fast"] = func(Env) (Measurement, error) { return Measurement{Value: 1e9}, nil }
	defer delete(measures, "test_fast")
	r := Run([]Budget{{ID: "T", Op: ">=", Target: 1, Measure: "test_fast"}}, Env{})
	if r[0].Met || r[0].Status() != "NOT ELIGIBLE" {
		t.Fatalf("got %s", r[0].Status())
	}
}

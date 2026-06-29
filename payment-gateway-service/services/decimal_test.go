package services

import "testing"

func TestDecimal_Add(t *testing.T) {
	got, err := decimalAdd("100.00", "25.1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "125.1234"
	if got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}

func TestDecimal_Sub(t *testing.T) {
	got, err := decimalSub("100.00", "25.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "74.5000" {
		t.Fatalf("got %s", got)
	}
}

func TestDecimal_GreaterEqual(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"100", "100", true},
		{"100.0001", "100", true},
		{"99.999", "100", false},
	}
	for _, c := range cases {
		got, err := decimalGreaterEqual(c.a, c.b)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%v >= %v = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

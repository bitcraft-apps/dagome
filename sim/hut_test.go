package sim

import "testing"

func TestPlaceHut(t *testing.T) {
	m, err := Parse(`
.F~.
....
....
`)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		p    Point
		ok   bool
	}{
		{"grass", Point{0, 0}, true},
		{"forest", Point{1, 0}, false},
		{"water", Point{2, 0}, false},
		{"gród", Point{3, 2}, false},
		{"hut", Point{0, 1}, false},
		{"outside left", Point{-1, 0}, false},
		{"outside bottom", Point{0, 3}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &World{Map: m, Grod: Grod{Point{2, 1}}, Huts: []Hut{{Woodcutter, Point{0, 1}}}}
			err := w.PlaceHut(tt.p)
			want := 1
			if tt.ok {
				want = 2
			}
			if (err == nil) != tt.ok {
				t.Errorf("PlaceHut(%v) error = %v, want ok = %v", tt.p, err, tt.ok)
			}
			if len(w.Huts) != want {
				t.Fatalf("%d huts, want %d", len(w.Huts), want)
			}
			if tt.ok && w.Huts[1] != (Hut{Woodcutter, tt.p}) {
				t.Errorf("new hut is %v, want a woodcutter at %v", w.Huts[1], tt.p)
			}
		})
	}
}

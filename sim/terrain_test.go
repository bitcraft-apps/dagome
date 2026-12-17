package sim

import "testing"

func TestParse(t *testing.T) {
	m, err := Parse(StartMap)
	if err != nil {
		t.Fatalf("StartMap: %v", err)
	}
	if m.W != 16 || m.H != 16 {
		t.Fatalf("StartMap size = %d×%d, want 16×16", m.W, m.H)
	}
	seen := map[Terrain]bool{}
	for _, tile := range m.Tiles {
		seen[tile] = true
	}
	for _, want := range []Terrain{Grass, Forest, Water} {
		if !seen[want] {
			t.Errorf("StartMap has no terrain %d", want)
		}
	}

	if _, err := Parse("....\n...\n"); err == nil {
		t.Error("Parse with a short line: got no error")
	}
}

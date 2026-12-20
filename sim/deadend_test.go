package sim

import "testing"

func TestDeadEnd(t *testing.T) {
	const land = `
F.......
........
........
........
`
	near, far := Point{0, 2}, Point{7, 3} // in and out of range of the forest
	tests := []struct {
		name   string
		wood   int // left on the forest tile
		logs   int
		house  Point // none if zero
		fields bool  // on every tile
		kind   HouseKind
		worker Ware
		want   bool
	}{
		{name: "house near trees", wood: 1, house: near, want: false},
		{name: "farmer near trees", wood: 1, house: near, kind: Farmer, want: false},
		{name: "last log on the way", house: near, worker: Log, want: false},
		{name: "palisade logs on the way are no new log", house: near, worker: PalisadeLogs, want: true},
		{name: "palisade logs on the way can pay for a house", wood: TreeWood, logs: HouseCost - PalisadeCost, house: far, worker: PalisadeLogs, want: false},
		{name: "no place for a house", wood: TreeWood, logs: HouseCost, fields: true, want: true},
		{name: "only grain on the way", house: near, worker: Grain, want: true},
		{name: "no wood left", logs: 100, want: true},
		{name: "no house and too few logs for one", wood: TreeWood, logs: HouseCost - 1, want: true},
		{name: "logs for a house near trees", wood: TreeWood, logs: HouseCost, want: false},
		{name: "house near too little wood is refused", wood: HouseCost - 1, logs: 2*HouseCost - 1, want: true},
		{name: "spare logs for a house near little wood", wood: 1, logs: 2 * HouseCost, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := Parse(land)
			if err != nil {
				t.Fatal(err)
			}
			m.Wood[0] = tt.wood
			w := &World{Map: m, Stronghold: Stronghold{Tile: Point{4, 1}, Logs: tt.logs}}
			if tt.house != (Point{}) {
				w.Houses = []House{{Kind: tt.kind, Tile: tt.house}}
				w.Workers = []Worker{{Tile: tt.house, Carrying: tt.worker}}
			}
			if tt.fields {
				for i := range m.Tiles {
					w.Fields = append(w.Fields, Field{Tile: Point{i % m.W, i / m.W}})
				}
			}
			if got := w.DeadEnd(); got != tt.want {
				t.Errorf("DeadEnd is %v, want %v", got, tt.want)
			}
		})
	}
}

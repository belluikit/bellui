package barlayout

import (
	"math"
	"testing"
)

func TestSlots(t *testing.T) {
	const auto = 0.6
	for _, tc := range []struct {
		name string
		bars []Bar
		want []Slot
	}{
		{"none", nil, nil},
		{"one, auto", []Bar{{}}, []Slot{{0, 0.6}}},
		{"one keeps the width it asks for", []Bar{{Width: 1.4}}, []Slot{{0, 1.4}}},
		{"a gap means nothing to one", []Bar{{Gap: 0.5}}, []Slot{{0, 0.6}}},
		{"two, auto", []Bar{{}, {}}, []Slot{{-0.15, 0.3}, {0.15, 0.3}}},
		{"two with half a bar between", []Bar{{}, {Gap: 0.5}}, []Slot{{-0.18, 0.24}, {0.18, 0.24}}},
		{"the last gap wins", []Bar{{Gap: 2}, {Gap: 0.5}}, []Slot{{-0.18, 0.24}, {0.18, 0.24}}},
		{"on top of each other", []Bar{{Gap: -1}, {}}, []Slot{{0, 0.6}, {0, 0.6}}},
		{"no further than that", []Bar{{Gap: -3}, {}}, []Slot{{0, 0.6}, {0, 0.6}}},
		{"a thin bar in a wide one", []Bar{{Width: 0.6, Gap: -1}, {Width: 0.3}}, []Slot{{0, 0.6}, {0, 0.3}}},
		{"half over each other", []Bar{{Gap: -0.5}, {}}, []Slot{{-0.1, 0.4}, {0.1, 0.4}}},
		{"a stack is one column", []Bar{{Stack: "a"}, {}, {Stack: "a"}}, []Slot{{-0.15, 0.3}, {0.15, 0.3}, {-0.15, 0.3}}},
		{"widths asked for", []Bar{{Width: 0.2}, {Width: 0.4}}, []Slot{{-0.2, 0.2}, {0.1, 0.4}}},
		{"a wide and an auto one", []Bar{{Width: 0.5}, {}}, []Slot{{-0.15, 0.5}, {0.25, 0.3}}},
		{"narrowed to the category", []Bar{{Width: 0.9}, {Width: 0.9}}, []Slot{{-0.25, 0.5}, {0.25, 0.5}}},
	} {
		got := Slots(tc.bars, auto)
		if len(got) != len(tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if math.Abs(float64(got[i].Offset-tc.want[i].Offset)) > 1e-4 || math.Abs(float64(got[i].Width-tc.want[i].Width)) > 1e-4 {
				t.Errorf("%s: bar %d is %+v, want %+v", tc.name, i, got[i], tc.want[i])
			}
		}
	}
}

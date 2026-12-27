package color

import (
	"openhue-cli/openhue/test"
	"testing"
)

func TestFindColorByName(t *testing.T) {

	color, err := FindColorByName("red")
	if err != nil {
		t.Fatalf("Color red should exits")
	}
	if !test.AlmostEqual32(color.X, 0.640075, 1e-6) {
		t.Fatalf("X for red should be %f", color.X)
	}
	if !test.AlmostEqual32(color.Y, 0.329971, 1e-6) {
		t.Fatalf("Y for red should be %f", color.Y)
	}
}

func TestCannotFindColorByName(t *testing.T) {

	_, err := FindColorByName("foobar")
	if err == nil {
		t.Fatalf("foobar color should not exist")
	}

}

// Expected values are the CIE xy coordinates of the CSS colors gray (#808080) and maroon (#800000).
func TestFindGrayAndMaroonByName(t *testing.T) {

	tests := []struct {
		name string
		x    float32
		y    float32
	}{
		{name: "gray", x: 0.3127, y: 0.3290},
		{name: "maroon", x: 0.6400, y: 0.3300},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			color, err := FindColorByName(tt.name)
			if err != nil {
				t.Fatalf("Color %s should exist", tt.name)
			}
			if !test.AlmostEqual32(color.X, tt.x, 1e-3) || !test.AlmostEqual32(color.Y, tt.y, 1e-3) {
				t.Fatalf("%s should be (%f, %f), obtained value is (%f, %f)", tt.name, tt.x, tt.y, color.X, color.Y)
			}
		})
	}
}

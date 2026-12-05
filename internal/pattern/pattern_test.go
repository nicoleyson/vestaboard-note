package pattern

import (
	"testing"

	"github.com/nicoleyson/vestaboard-note/internal/boardtest"
	"github.com/nicoleyson/vestaboard-note/internal/layout"
)

func TestGenerate(t *testing.T) {
	for _, name := range Names {
		t.Run(name, func(t *testing.T) {
			lines, err := Generate(name)
			if err != nil {
				t.Fatal(err)
			}
			boardtest.Check(t, lines)
		})
	}
	if _, err := Generate("doesnotexist"); err == nil {
		t.Error("Generate(unknown) succeeded, want an error")
	}
}

func TestRandom(t *testing.T) {
	for range 10 {
		boardtest.Check(t, Random())
	}
}

func TestNamesMatchGenerators(t *testing.T) {
	if len(Names) != len(generators) {
		t.Errorf("Names has %d entries, generators %d", len(Names), len(generators))
	}
	for _, n := range Names {
		if _, ok := generators[n]; !ok {
			t.Errorf("Names lists %q with no generator", n)
		}
	}
}

// Every generator fills the board whatever the size of its palette.
func TestGeneratorsFillTheBoard(t *testing.T) {
	palettes := [][]int{{layout.White}, {layout.Red, layout.White}, brightColors}
	for name, g := range generators {
		t.Run(name, func(t *testing.T) {
			for _, pal := range palettes {
				boardtest.Check(t, g.draw(pal).Lines())
			}
		})
	}
}

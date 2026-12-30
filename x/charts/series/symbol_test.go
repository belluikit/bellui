package series

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/internal/pool"
)

func TestCreateSymbol_Circle(t *testing.T) {
	pos := geo.NewPos(100, 100)
	c := color.NRGBA{R: 255, A: 255}
	obj := CreateSymbol(SymbolCircle, 10, pos, c)
	if obj == nil {
		t.Fatal("expected non-nil object for SymbolCircle")
	}
	circle, ok := obj.(*canvas.Circle)
	if !ok {
		t.Fatal("expected *canvas.Circle")
	}
	if circle.Position1().X != 95 || circle.Position1().Y != 95 {
		t.Errorf("circle Position1 = %v, want (95, 95)", circle.Position1())
	}
	if circle.Position2().X != 105 || circle.Position2().Y != 105 {
		t.Errorf("circle Position2 = %v, want (105, 105)", circle.Position2())
	}
}

func TestCreateSymbol_Rect(t *testing.T) {
	obj := CreateSymbol(SymbolRect, 8, geo.NewPos(50, 50), color.White)
	if obj == nil {
		t.Fatal("expected non-nil object for SymbolRect")
	}
	if _, ok := obj.(*canvas.Rectangle); !ok {
		t.Fatal("expected *canvas.Rectangle")
	}
}

func TestCreateSymbol_None(t *testing.T) {
	obj := CreateSymbol(SymbolNone, 8, geo.NewPos(0, 0), color.White)
	if obj != nil {
		t.Error("SymbolNone should return nil")
	}
}

// Triangle and diamond symbols are regular polygons in the symbol's box, with
// and without the pool. They used to be drawn as the square (#343).
func TestCreateSymbol_TriangleAndDiamondArePolygons(t *testing.T) {
	for _, tc := range []struct {
		sym   SymbolType
		sides uint
	}{{SymbolTriangle, 3}, {SymbolDiamond, 4}} {
		for _, p := range []*pool.ObjectPool{nil, pool.New()} {
			obj := CreatePooledSymbol(p, tc.sym, 8, geo.NewPos(50, 50), color.White)
			poly, ok := obj.(*canvas.Polygon)
			if !ok {
				t.Fatalf("symbol %d (pooled %v) is a %T, want *canvas.Polygon", tc.sym, p != nil, obj)
			}
			if poly.Sides() != tc.sides || poly.Angle() != 0 {
				t.Errorf("symbol %d (pooled %v): %d sides at %v degrees, want %d at 0", tc.sym, p != nil, poly.Sides(), poly.Angle(), tc.sides)
			}
			if poly.Position() != geo.NewPos(46, 46) || poly.Size() != geo.NewSize(8, 8) {
				t.Errorf("symbol %d (pooled %v): at %v size %v, want the 8x8 box centred on (50,50)", tc.sym, p != nil, poly.Position(), poly.Size())
			}
		}
	}
}

// Drawn, a triangle and a diamond leave the corners of their box empty,
// where the square fills them, and all three cover the centre.
func TestCreateSymbol_ShapesAsDrawn(t *testing.T) {
	test.NewTempApp(t)
	red := color.NRGBA{R: 255, A: 255}
	for _, tc := range []struct {
		sym        SymbolType
		cornerFill bool
	}{{SymbolRect, true}, {SymbolTriangle, false}, {SymbolDiamond, false}} {
		sym := CreateSymbol(tc.sym, 20, geo.NewPos(20, 20), red)
		w := test.NewTempWindow(t, container.NewWithoutLayout(sym))
		w.SetPadded(false)
		w.Resize(geo.NewSize(40, 40))
		img := w.Canvas().Capture()
		isRed := func(x, y int) bool {
			r, g, b, _ := img.At(x, y).RGBA()
			return r > 0xf000 && g < 0x1000 && b < 0x1000
		}
		if !isRed(20, 20) {
			t.Errorf("symbol %d: centre (20,20) is %v, want the fill", tc.sym, img.At(20, 20))
		}
		if got := isRed(11, 11); got != tc.cornerFill {
			t.Errorf("symbol %d: box corner (11,11) filled = %v, want %v", tc.sym, got, tc.cornerFill)
		}
	}
}

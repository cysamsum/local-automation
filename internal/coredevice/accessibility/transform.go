package accessibility

import "cmp"

// AXP attribute 59 reads the native parameterized attribute
// parameters["parameter"]["attribute"] with
// parameters["parameter"]["parameter"] (iPadOS 27.3 24C65). Asked of the
// system-wide element, BackBoard answers 91503, [point, contextId, displayId],
// with the point carried through the transform CAWindowServer composes for the
// layers that show the context on the display, whatever hosts and scales them,
// in points of the display in its digitizer's orientation (24B91020
// BackBoard.axbundle 0x22b275308, 0x22b27c1b8; 24B91020 QuartzCore
// 0x184421fe0, 0x1844220b0).
const (
	attributeParameterized   = 59
	parameterizedFromContext = 91503
)

const transformUnit = 1024

type Transform struct {
	Origin, X, Y LayoutPoint
}

func (t Transform) Point(at LayoutPoint) LayoutPoint {
	return LayoutPoint{X: t.Origin.X + t.X.X*at.X + t.Y.X*at.Y, Y: t.Origin.Y + t.X.Y*at.X + t.Y.Y*at.Y}
}

func (b *Batch) Transform(context uint64, display int) *Result[Transform] {
	result := &Result[Transform]{}
	var corner, right LayoutPoint
	b.convert(context, display, LayoutPoint{X: transformUnit, Y: transformUnit}, result, func(at LayoutPoint) { corner = at })
	b.convert(context, display, LayoutPoint{X: transformUnit}, result, func(at LayoutPoint) { right = at })
	b.convert(context, display, LayoutPoint{Y: transformUnit}, result, func(below LayoutPoint) {
		result.Value = Transform{
			Origin: LayoutPoint{X: right.X + below.X - corner.X, Y: right.Y + below.Y - corner.Y},
			X:      LayoutPoint{X: (corner.X - below.X) / transformUnit, Y: (corner.Y - below.Y) / transformUnit},
			Y:      LayoutPoint{X: (corner.X - right.X) / transformUnit, Y: (corner.Y - right.Y) / transformUnit},
		}
	})
	return result
}

func (b *Batch) convert(context uint64, display int, point LayoutPoint, result *Result[Transform], answered func(LayoutPoint)) {
	parameter := []any{point.archiveObject(), int64(context), int64(display)}
	b.add(remoteRequest{kind: requestAttribute, attribute: attributeParameterized, params: map[string]any{"parameter": map[string]any{
		"attribute": int64(parameterizedFromContext), "parameter": parameter,
	}}}, func(response remoteResponse, _ *Batch) error {
		at := decodeLayoutPoint(response.value)
		if result.Code == 0 && (response.code != 0 || at == nil) {
			result.Code = cmp.Or(response.code, errorNoElement)
		}
		if result.Code == 0 {
			answered(*at)
		}
		return nil
	})
}

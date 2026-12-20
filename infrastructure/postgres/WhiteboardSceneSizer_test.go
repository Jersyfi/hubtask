// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"fmt"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// typicalNote is a note as people write them: a 20-character id, coordinates with decimals, a
// short sentence and a colour.
func typicalNote(i int) whiteboard.Element {
	return whiteboard.Element{
		ID: fmt.Sprintf("n%019d", i), Kind: whiteboard.KindSticky, X: 12345.6, Y: 7890.1, Width: 160, Height: 160,
		Text: "Book the train early and ask the team who joins in spring", Colour: shared.LabelTokenAmber,
	}
}

// typicalStroke is a drawn line of 40 points at the pen's 0.1 precision.
func typicalStroke(i int) whiteboard.Element {
	points := make([]whiteboard.Point, 40)
	for p := range points {
		points[p] = whiteboard.Point{X: float64(1005+73*p) / 10, Y: float64(2007+311*(p%7)) / 10}
	}
	return whiteboard.Element{
		ID: fmt.Sprintf("s%019d", i), Kind: whiteboard.KindStroke, X: 1234.5, Y: 678.9, Width: 400, Height: 300,
		Colour: shared.LabelTokenBlue, Pen: whiteboard.PenPen, Points: points,
	}
}

// UC-CNV-01 check 24: the sizer measures what the column stores, and a board of 5,000 typical
// notes or 5,000 typical strokes stays inside the saved scene's 4 MiB.
func TestTheStoredSizesOfAFullBoard(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func(int) whiteboard.Element
	}{{"notes", typicalNote}, {"strokes", typicalStroke}} {
		t.Run(tc.name, func(t *testing.T) {
			scene := whiteboard.Scene{Elements: make([]whiteboard.Element, whiteboard.MaxElements)}
			for i := range scene.Elements {
				scene.Elements[i] = tc.make(i)
			}
			raw, err := EncodeScene(scene)
			if err != nil {
				t.Fatal(err)
			}
			size, err := WhiteboardSceneSizer{}.Bytes(scene)
			if err != nil || size != len(raw) {
				t.Fatalf("measured %d, %v; the stored form is %d bytes", size, err, len(raw))
			}
			t.Logf("5,000 %s: %d bytes (%.2f MiB)", tc.name, size, float64(size)/(1<<20))
			if size > whiteboard.MaxSceneBytes {
				t.Errorf("5,000 typical %s are %d bytes, over the limit of %d", tc.name, size, whiteboard.MaxSceneBytes)
			}
		})
	}
}

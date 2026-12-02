package jobs

import (
	"errors"
	"math"
	"testing"
)

func TestTrimCuts(t *testing.T) {
	// single kept segment collapses into a plain trim
	o, err := trimCuts(ExportOptions{Start: 0, End: 10, Cuts: [][2]float64{{0, 4}}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(o.Cuts) != 0 || o.Start != 4 || o.End != 10 {
		t.Fatalf("got start=%v end=%v cuts=%v", o.Start, o.End, o.Cuts)
	}

	// cut covering entire range fails with errNothingLeft
	_, err = trimCuts(ExportOptions{Start: 0, End: 10, Cuts: [][2]float64{{0, 10}}})
	if !errors.Is(err, errNothingLeft) {
		t.Fatalf("expected errNothingLeft, got %v", err)
	}

	// middle cut keeps two segments
	o, err = trimCuts(ExportOptions{Start: 0, End: 10, Cuts: [][2]float64{{3, 6}}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(o.Cuts) != 1 {
		t.Fatalf("expected cuts preserved, got %v", o.Cuts)
	}
}

func TestPreviewOptionsSkipsCuts(t *testing.T) {
	// middle cut leaves [0, 3] and [6, 10]; preview should center in the longest kept segment [6, 10]
	o, err := previewOptions(ExportOptions{Start: 0, End: 10, Cuts: [][2]float64{{3, 6}}, TargetMB: 8})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(o.Cuts) != 0 || o.TargetMB != 0 {
		t.Fatalf("expected cuts cleared and targetMB=0, got cuts=%v targetMB=%v", o.Cuts, o.TargetMB)
	}
	if math.Abs(o.Start-6.5) > 1e-6 || math.Abs(o.End-9.5) > 1e-6 {
		t.Fatalf("expected [6.5, 9.5], got [%v, %v]", o.Start, o.End)
	}
}

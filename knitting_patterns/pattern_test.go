package pattern_test

import (
	"slices"
	"strings"
	"testing"

	pattern "knitting_patterns"
)

func TestExpandsEachAbbreviationToItsStitch(t *testing.T) {
	got, err := pattern.NewExpander().Expand("k p yo sl")
	want := []string{"knit", "purl", "yarn over", "slip"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Expand = %v, %v, want %v", got, err, want)
	}
}

func TestANumberAfterAStitchRepeatsIt(t *testing.T) {
	got, err := pattern.NewExpander().Expand("k2 p3")
	want := []string{"knit", "knit", "purl", "purl", "purl"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Expand = %v, %v, want %v", got, err, want)
	}
}

func TestAbbreviationsMayContainDigits(t *testing.T) {
	got, err := pattern.NewExpander().Expand("k2t2")
	want := []string{"knit two together", "knit two together"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Expand = %v, %v, want %v", got, err, want)
	}
}

func TestUnknownStitchesAreReportedWithTheInstruction(t *testing.T) {
	_, err := pattern.NewExpander().Expand("k2 cable4")
	if err == nil {
		t.Fatal("Expand succeeded, want an error")
	}
	if msg := err.Error(); !strings.Contains(msg, `"k2 cable4"`) || !strings.Contains(msg, `"cable"`) {
		t.Errorf("Expand error = %q, want it to name the instruction and the stitch", msg)
	}
}

func TestAnExpanderCanBeReused(t *testing.T) {
	expander := pattern.NewExpander()
	if _, err := expander.Expand("k4"); err != nil {
		t.Fatal(err)
	}
	got, err := expander.Expand("p")
	if err != nil || !slices.Equal(got, []string{"purl"}) {
		t.Errorf("second Expand = %v, %v, want [purl]", got, err)
	}
}

func TestEarlierResultsAreNotChangedByLaterRows(t *testing.T) {
	expander := pattern.NewExpander()
	first, err := expander.Expand("k")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expander.Expand("p"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first, []string{"knit"}) {
		t.Errorf("first row became %v, want [knit]", first)
	}
}

func TestCountsTheStitchesInARow(t *testing.T) {
	got, err := pattern.NewExpander().StitchCount("k2 yo k2t p3")
	if err != nil || got != 7 {
		t.Errorf("StitchCount = %d, %v, want 7", got, err)
	}
}

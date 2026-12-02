package pattern

import (
	"fmt"
	"strconv"
	"strings"
)

type Expander struct {
	glossary    map[string]string
	instruction string
	stitches    []string
}

func NewExpander() *Expander {
	return &Expander{glossary: map[string]string{
		"k":   "knit",
		"p":   "purl",
		"yo":  "yarn over",
		"sl":  "slip",
		"k2t": "knit two together",
	}}
}

func (e *Expander) Expand(instruction string) ([]string, error) {
	e.instruction = instruction
	e.stitches = nil
	for _, step := range strings.Fields(instruction) {
		if err := e.addStep(step); err != nil {
			return nil, err
		}
	}
	return e.stitches, nil
}

func (e *Expander) addStep(step string) error {
	abbreviation := step
	repeats := 1
	if i := strings.LastIndexAny(step, "abcdefghijklmnopqrstuvwxyz"); i+1 < len(step) {
		abbreviation = step[:i+1]
		n, err := strconv.Atoi(step[i+1:])
		if err != nil {
			return fmt.Errorf("%q: bad repeat count in %q", e.instruction, step)
		}
		repeats = n
	}
	name, ok := e.glossary[abbreviation]
	if !ok {
		return fmt.Errorf("%q: unknown stitch %q", e.instruction, abbreviation)
	}
	for range repeats {
		e.stitches = append(e.stitches, name)
	}
	return nil
}

func (e *Expander) StitchCount(instruction string) (int, error) {
	stitches, err := e.Expand(instruction)
	return len(stitches), err
}

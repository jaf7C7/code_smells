package escape

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const hintPenalty = 2 * time.Minute

var ErrNoHintsLeft = errors.New("no hints left")

type Game struct {
	answers   map[string]string
	solved    map[string]bool
	hintsLeft int
	hintsUsed int
}

func NewGame(answers map[string]string, hints int) *Game {
	return &Game{answers: answers, solved: map[string]bool{}, hintsLeft: hints}
}

func (g *Game) Solve(puzzle, guess string) (bool, error) {
	answer, ok := g.answers[puzzle]
	if !ok {
		return false, fmt.Errorf("no puzzle called %q", puzzle)
	}
	if !strings.EqualFold(strings.TrimSpace(guess), answer) {
		return false, nil
	}
	g.solved[puzzle] = true
	return true, nil
}

func (g *Game) Solved() int {
	return len(g.solved)
}

func (g *Game) Escaped() bool {
	return len(g.solved) == len(g.answers)
}

func (g *Game) Hint() error {
	if g.hintsLeft == 0 {
		return ErrNoHintsLeft
	}
	g.hintsLeft--
	g.hintsUsed++
	return nil
}

func (g *Game) FinalTime(elapsed time.Duration) time.Duration {
	return elapsed + time.Duration(g.hintsUsed)*hintPenalty
}

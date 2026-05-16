// Package sm2 implements the SuperMemo 2 (SM-2) spaced-repetition algorithm.
//
// SM-2 is the algorithm originally published by Piotr Wozniak in 1988 and
// popularised by SuperMemo and Anki. Given a learner's self-graded recall
// quality, it adjusts each card's interval, repetition count, and ease factor
// (EF), and schedules the next review date.
//
// This package is intentionally tiny and has no dependencies. It exposes a
// Card data struct and a Review method. Storage, sessions, and daily planning
// are out of scope — see github.com/antonefremov/srsplan for a planner built
// on top of this package.
package sm2

import "time"

// Quality is the learner's self-assessment of recall after a review.
//
// Note: this scale runs 0 (best) → 3 (worst), with four levels. The original
// SM-2 paper uses 0–5 with 5 = perfect. The mapping used here corresponds to
// the deltas defined in DefaultReviewer; if you need the full 0–5 scale,
// construct your own Reviewer with the appropriate delta table.
type Quality int

const (
	// SolvedInOneGo: recalled immediately with no hesitation.
	SolvedInOneGo Quality = iota
	// SolvedWithLittleDifficulties: recalled after some thought.
	SolvedWithLittleDifficulties
	// SolvedWithBigStruggle: recalled, but only after significant effort.
	SolvedWithBigStruggle
	// NotSolved: failed to recall.
	NotSolved
)

// DefaultMaxInterval caps the scheduling interval (in days). The classic SM-2
// has no upper bound; capping prevents very-long-tail cards drifting beyond
// useful review horizons. Override via Reviewer.MaxInterval.
const DefaultMaxInterval = 38

// Card holds the SM-2 state for a single learnable item. Persist it alongside
// whatever domain data your application owns (problem URL, flashcard text…).
type Card struct {
	Interval   int       `json:"interval"`
	Repetition int       `json:"repetition"`
	EF         float64   `json:"ef"`
	Due        time.Time `json:"due"`
}

// New returns a Card initialised with EF = 2.5 (the SM-2 default starting
// ease) and a Due date far in the future, so that an unreviewed card is not
// surfaced as "due" until it has been reviewed at least once.
func New() *Card {
	return &Card{
		EF:  2.5,
		Due: time.Now().UTC().AddDate(2, 0, 0),
	}
}

// Reviewer encapsulates SM-2 configuration. The zero value is not usable;
// prefer DefaultReviewer() or construct one explicitly.
type Reviewer struct {
	// MaxInterval caps Interval (in days) after each review.
	MaxInterval int
	// MinEF is the lower bound for the ease factor. Classic SM-2 uses 1.3.
	MinEF float64
	// EFDelta maps each Quality value to the change applied to EF.
	EFDelta map[Quality]float64
}

// DefaultReviewer returns a Reviewer using the same deltas, EF floor, and
// MaxInterval as the original grind75 bot implementation.
func DefaultReviewer() *Reviewer {
	return &Reviewer{
		MaxInterval: DefaultMaxInterval,
		MinEF:       1.3,
		EFDelta: map[Quality]float64{
			NotSolved:                    -0.8,
			SolvedWithBigStruggle:        -0.3,
			SolvedWithLittleDifficulties: 0,
			SolvedInOneGo:                0.3,
		},
	}
}

// Review applies an SM-2 update to the card using DefaultReviewer.
func (c *Card) Review(q Quality) {
	DefaultReviewer().Review(c, q)
}

// Review applies an SM-2 update to the card using the receiver's configuration.
//
// Behaviour:
//   - On a failed recall (NotSolved): Repetition resets to 0 and Interval to 1.
//   - On a successful recall: Repetition increments; Interval follows the
//     SM-2 schedule of 1, 6, then Interval*EF.
//   - EF is adjusted by the configured delta and clamped at MinEF.
//   - Due is set to now + Interval days (UTC).
func (r *Reviewer) Review(c *Card, q Quality) {
	if q == NotSolved {
		c.Repetition = 0
		c.Interval = 1
	} else {
		c.Repetition++
		switch c.Repetition {
		case 1:
			c.Interval = 1
		case 2:
			c.Interval = 6
		default:
			c.Interval = int(float64(c.Interval) * c.EF)
		}
		if r.MaxInterval > 0 && c.Interval > r.MaxInterval {
			c.Interval = r.MaxInterval
		}
	}

	c.EF += r.EFDelta[q]
	if c.EF < r.MinEF {
		c.EF = r.MinEF
	}

	c.Due = time.Now().UTC().AddDate(0, 0, c.Interval)
}

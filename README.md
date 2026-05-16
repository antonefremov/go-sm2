# go-sm2

Tiny, dependency-free implementation of the **SuperMemo 2 (SM-2)** spaced-repetition algorithm in Go.

SM-2, originally published by Piotr Wozniak in 1988, is the algorithm behind SuperMemo, Anki, and most modern spaced-repetition systems. Given a learner's self-graded recall quality, it adjusts a card's interval, repetition count, and ease factor (EF), and schedules the next review.

This package is the algorithm only. For a daily planner built on top — blending new items with due reviews, ramping the review ratio over time, and persisting sessions — see [`srsplan`](https://github.com/antonefremov/srsplan).

## Install

```sh
go get github.com/antonefremov/go-sm2
```

## Usage

```go
package main

import (
    "fmt"

    "github.com/antonefremov/go-sm2"
)

func main() {
    card := sm2.New()
    fmt.Printf("new: ef=%.2f int=%d due=%s\n", card.EF, card.Interval, card.Due)

    card.Review(sm2.SolvedInOneGo)
    fmt.Printf("after 1st pass: ef=%.2f int=%d due=%s\n", card.EF, card.Interval, card.Due)

    card.Review(sm2.SolvedInOneGo)
    fmt.Printf("after 2nd pass: ef=%.2f int=%d due=%s\n", card.EF, card.Interval, card.Due)

    card.Review(sm2.NotSolved)
    fmt.Printf("after failure:  ef=%.2f int=%d due=%s\n", card.EF, card.Interval, card.Due)
}
```

Persist the `Card` alongside whatever domain data you own (problem URL, flashcard text, vocabulary word…). The library does not touch storage.

## Quality scale

This package uses a four-level quality scale, ordered **best → worst**:

| Constant                         | Meaning                                    | EF Δ  |
| -------------------------------- | ------------------------------------------ | ----- |
| `SolvedInOneGo` (0)              | Recalled immediately, no hesitation        | +0.3  |
| `SolvedWithLittleDifficulties`   | Recalled after some thought                |  0.0  |
| `SolvedWithBigStruggle`          | Recalled, but only after significant effort| −0.3  |
| `NotSolved` (3)                  | Failed to recall — resets repetition       | −0.8  |

> **Note:** The original SM-2 paper uses a 0–5 scale with 5 = perfect. This package inverts that for ergonomic reasons (0 = best is intuitive when listing buttons "easiest → hardest"). If you need the canonical 0–5 mapping, construct your own `Reviewer` with the desired `EFDelta` table.

## Customising

```go
r := &sm2.Reviewer{
    MaxInterval: 365,        // cap interval at 1 year
    MinEF:       1.3,        // classic SM-2 floor
    EFDelta: map[sm2.Quality]float64{
        sm2.SolvedInOneGo:                 0.3,
        sm2.SolvedWithLittleDifficulties:  0.0,
        sm2.SolvedWithBigStruggle:        -0.3,
        sm2.NotSolved:                    -0.8,
    },
}

r.Review(card, sm2.SolvedInOneGo)
```

The default `Card.Review(q)` uses `DefaultReviewer()` with `MaxInterval = 38`, matching the original implementation this library was extracted from.

## License

MIT — see [LICENSE](LICENSE).

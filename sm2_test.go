package sm2

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	c := New()

	if c.EF != 2.5 {
		t.Errorf("Expected initial EF = 2.5, got %f", c.EF)
	}
	if c.Repetition != 0 {
		t.Errorf("Expected initial Repetition = 0, got %d", c.Repetition)
	}
	if c.Interval != 0 {
		t.Errorf("Expected initial Interval = 0, got %d", c.Interval)
	}

	expectedDue := time.Now().UTC().AddDate(2, 0, 0)
	if c.Due.Sub(expectedDue).Abs() > time.Second {
		t.Errorf("Expected Due ~2 years from now, got %v", c.Due)
	}
}

func TestReview_NotSolved(t *testing.T) {
	c := New()
	c.Repetition = 5
	c.Interval = 20
	c.EF = 2.0

	c.Review(NotSolved)

	if c.Repetition != 0 {
		t.Errorf("Expected Repetition = 0, got %d", c.Repetition)
	}
	if c.Interval != 1 {
		t.Errorf("Expected Interval = 1, got %d", c.Interval)
	}
	if c.EF != 1.3 {
		t.Errorf("Expected EF floored at 1.3, got %f", c.EF)
	}

	expectedDue := time.Now().UTC().AddDate(0, 0, 1)
	if c.Due.Sub(expectedDue).Abs() > time.Second {
		t.Errorf("Expected Due 1 day out, got %v", c.Due)
	}
}

func TestReview_FirstRepetition(t *testing.T) {
	c := New()
	c.Review(SolvedInOneGo)

	if c.Repetition != 1 {
		t.Errorf("Expected Repetition = 1, got %d", c.Repetition)
	}
	if c.Interval != 1 {
		t.Errorf("Expected Interval = 1, got %d", c.Interval)
	}
	if c.EF != 2.8 {
		t.Errorf("Expected EF = 2.8, got %f", c.EF)
	}
}

func TestReview_SecondRepetition(t *testing.T) {
	c := New()
	c.Review(SolvedInOneGo)
	c.Review(SolvedInOneGo)

	if c.Repetition != 2 {
		t.Errorf("Expected Repetition = 2, got %d", c.Repetition)
	}
	if c.Interval != 6 {
		t.Errorf("Expected Interval = 6, got %d", c.Interval)
	}

	expectedEF := 3.1
	if c.EF < expectedEF-0.0001 || c.EF > expectedEF+0.0001 {
		t.Errorf("Expected EF ≈ 3.1, got %f", c.EF)
	}
}

func TestReview_ThirdRepetitionMultiplies(t *testing.T) {
	c := New()
	c.Review(SolvedInOneGo) // EF: 2.8, Int: 1
	c.Review(SolvedInOneGo) // EF: 3.1, Int: 6

	efBefore := c.EF
	c.Review(SolvedInOneGo)

	if c.Repetition != 3 {
		t.Errorf("Expected Repetition = 3, got %d", c.Repetition)
	}
	expected := int(6.0 * efBefore)
	if c.Interval != expected {
		t.Errorf("Expected Interval = %d, got %d", expected, c.Interval)
	}
}

func TestReview_MaxIntervalCap(t *testing.T) {
	c := New()
	c.Repetition = 10
	c.Interval = 50
	c.EF = 3.0

	c.Review(SolvedInOneGo)

	if c.Interval != DefaultMaxInterval {
		t.Errorf("Expected Interval capped at %d, got %d", DefaultMaxInterval, c.Interval)
	}
}

func TestReview_QualityDeltas(t *testing.T) {
	cases := []struct {
		q     Quality
		delta float64
		name  string
	}{
		{SolvedInOneGo, 0.3, "SolvedInOneGo"},
		{SolvedWithLittleDifficulties, 0.0, "SolvedWithLittleDifficulties"},
		{SolvedWithBigStruggle, -0.3, "SolvedWithBigStruggle"},
		{NotSolved, -0.8, "NotSolved"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			initial := c.EF
			c.Review(tc.q)
			expected := initial + tc.delta
			if c.EF != expected {
				t.Errorf("Expected EF = %f, got %f", expected, c.EF)
			}
		})
	}
}

func TestReview_EFFloor(t *testing.T) {
	c := New()
	c.EF = 1.5
	c.Review(NotSolved)
	if c.EF != 1.3 {
		t.Errorf("Expected EF floored at 1.3, got %f", c.EF)
	}
	c.Review(NotSolved)
	if c.EF != 1.3 {
		t.Errorf("Expected EF to remain at 1.3, got %f", c.EF)
	}
}

func TestReview_CustomReviewer(t *testing.T) {
	r := &Reviewer{
		MaxInterval: 10,
		MinEF:       1.0,
		EFDelta: map[Quality]float64{
			SolvedInOneGo: 0.5,
			NotSolved:     -1.0,
		},
	}

	c := New()
	c.Repetition = 5
	c.Interval = 30
	c.EF = 2.5

	r.Review(c, SolvedInOneGo)

	if c.Interval != 10 {
		t.Errorf("Expected Interval capped at 10, got %d", c.Interval)
	}
	if c.EF != 3.0 {
		t.Errorf("Expected EF = 3.0, got %f", c.EF)
	}
}

func TestReview_DueDateUTC(t *testing.T) {
	c := New()
	c.Review(SolvedInOneGo)
	if c.Due.Location() != time.UTC {
		t.Errorf("Expected Due in UTC, got %v", c.Due.Location())
	}
}

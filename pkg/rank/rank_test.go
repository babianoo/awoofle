package rank

import (
	"math"
	"testing"
)

// The first three are the example in the README.
func TestScore(t *testing.T) {
	for _, tt := range []struct {
		likes, dislikes int
		want            float64
	}{
		{40, 10, 0.67},
		{3, 0, 0.44},
		{1, 0, 0.21},
		{0, 0, 0},
		{0, 5, 0},
		{10, 5, 0.42},
	} {
		if got := Score(tt.likes, tt.dislikes); math.Abs(got-tt.want) > 0.005 {
			t.Errorf("Score(%d, %d) = %.3f, want %.2f", tt.likes, tt.dislikes, got, tt.want)
		}
	}
}

func TestScoreMakesSense(t *testing.T) {
	for likes := range 60 {
		for dislikes := range 60 {
			score := Score(likes, dislikes)
			if score < 0 || score >= 1 || math.IsNaN(score) {
				t.Fatalf("Score(%d, %d) = %v", likes, dislikes, score)
			}
			if Score(likes+1, dislikes) <= score {
				t.Errorf("a like more than %d, %d doesn't help", likes, dislikes)
			}
			if likes > 0 && Score(likes, dislikes+1) >= score {
				t.Errorf("a dislike more than %d, %d doesn't hurt", likes, dislikes)
			}
		}
	}
}

func TestCompare(t *testing.T) {
	// From best to worst.
	order := [][2]int{{40, 10}, {3, 0}, {2, 1}, {1, 0}, {1, 3}, {0, 0}, {0, 1}, {0, 5}}
	for i, a := range order {
		for j, b := range order {
			got := Compare(a[0], a[1], b[0], b[1])
			if (i < j) != (got < 0) || (i > j) != (got > 0) {
				t.Errorf("Compare(%v, %v) = %d", a, b, got)
			}
		}
	}
}

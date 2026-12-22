package rank

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

type dog struct{ id, likes, dislikes int }

func compareDogs(a, b dog) int {
	return cmp.Or(
		Compare(a.likes, a.dislikes, b.likes, b.dislikes),
		cmp.Compare(b.id, a.id), // the newest first
	)
}

// makeDogs makes dogs like real ones: most have few votes.
func makeDogs(n int) []dog {
	random := rand.New(rand.NewPCG(1, 2)) // the same "random" dogs every time
	dogs := make([]dog, n)
	for i := range dogs {
		votes := random.IntN(1 + random.IntN(30))
		likes := random.IntN(votes + 1)
		dogs[i] = dog{i, likes, votes - likes}
	}
	return dogs
}

func sortAll(dogs []dog, k int) []dog {
	all := slices.Clone(dogs)
	slices.SortFunc(all, compareDogs)
	return all[:min(k, len(all))]
}

// Top has to give exactly the start of the sorted list.
func TestTop(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 20, 21, 100, 5000} {
		dogs := makeDogs(n)
		before := slices.Clone(dogs)
		for _, k := range []int{0, 1, 2, 3, 7, 20, 21, 100, n, n + 5} {
			if got, want := Top(dogs, k, compareDogs), sortAll(dogs, k); !slices.Equal(got, want) {
				t.Errorf("the best %d of %d dogs are wrong", k, n)
			}
		}
		if !slices.Equal(dogs, before) {
			t.Errorf("Top changed the list of %d dogs", n)
		}
	}
}

// go test ./pkg/rank -bench . -run XXX
func BenchmarkBest20(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		dogs := makeDogs(n)
		b.Run(fmt.Sprintf("heap/%d", n), func(b *testing.B) {
			for b.Loop() {
				Top(dogs, 20, compareDogs)
			}
		})
		b.Run(fmt.Sprintf("sort/%d", n), func(b *testing.B) {
			for b.Loop() {
				sortAll(dogs, 20)
			}
		})
	}
}

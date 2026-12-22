// Package rank decides which of two things people like more, from their likes
// and dislikes.
//
// It uses the Wilson score, which the README explains: "Given these votes,
// what is the lowest share of people we can be 95% sure actually like this?"
// So 40 likes and 10 dislikes beat a single like, even though the single like
// is 100%.
package rank

import (
	"cmp"
	"math"
)

// z is the number for "95% sure".
const z = 1.96

// Score returns the Wilson score, from 0 (nobody likes it, or nobody voted
// yet) to almost 1.
func Score(likes, dislikes int) float64 {
	if likes == 0 {
		// The formula gives 0 here too, but only almost, because computers
		// round. Without votes, it would divide by 0.
		return 0
	}
	n := float64(likes + dislikes)
	p := float64(likes) / n
	return (p + z*z/(2*n) - z*math.Sqrt(p*(1-p)/n+z*z/(4*n*n))) / (1 + z*z/n)
}

// Compare says which of two things comes first: it's negative if a does,
// positive if b does, and 0 if their votes are equally good. Use it with
// slices.SortFunc.
func Compare(aLikes, aDislikes, bLikes, bDislikes int) int {
	return cmp.Or(
		cmp.Compare(Score(bLikes, bDislikes), Score(aLikes, aDislikes)), // the highest first
		// Without any likes the score is always 0, so 5 dislikes would count
		// the same as no votes at all.
		cmp.Compare(aDislikes, bDislikes),
	)
}

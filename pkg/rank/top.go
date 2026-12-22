package rank

// Top returns the k best things, the best first. compare is like in
// slices.SortFunc: negative if a is better than b. It doesn't change things.
//
// Sorting everything to get the best 20 of 100,000 dogs would be a waste,
// because the order of the other 99,980 doesn't matter. This looks at every
// dog once and only remembers the k best ones so far, in a heap: a tree where
// the worst one is always at the top. Most dogs are worse than that one, and
// are done after a single comparison. A better one takes its place and sinks
// to where it belongs, which takes at most log k steps.
//
// So this takes O(n log k) time and O(k) memory. Sorting takes O(n log n)
// time.
func Top[T any](things []T, k int, compare func(a, b T) int) []T {
	k = min(k, len(things))
	if k <= 0 {
		return nil
	}

	h := heap[T]{items: append([]T(nil), things[:k]...), compare: compare}
	for i := k/2 - 1; i >= 0; i-- {
		h.sink(i)
	}
	for _, thing := range things[k:] {
		if compare(thing, h.items[0]) < 0 {
			h.items[0] = thing
			h.sink(0)
		}
	}

	// Take out the worst one again and again, and fill in the answer from the
	// back.
	top := h.items
	for last := len(top) - 1; last > 0; last-- {
		top[0], top[last] = top[last], top[0]
		h.items = top[:last]
		h.sink(0)
	}
	return top
}

// heap is a tree in a list: the children of item i are items 2i+1 and 2i+2.
// Every item is worse than its children, so the worst of all is item 0.
type heap[T any] struct {
	items   []T
	compare func(a, b T) int
}

// sink moves item i down until it's worse than its children.
func (h heap[T]) sink(i int) {
	for {
		worst := i
		for child := 2*i + 1; child <= 2*i+2 && child < len(h.items); child++ {
			if h.compare(h.items[child], h.items[worst]) > 0 {
				worst = child
			}
		}
		if worst == i {
			return
		}
		h.items[i], h.items[worst] = h.items[worst], h.items[i]
		i = worst
	}
}

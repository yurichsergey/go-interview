//go:build solution

package exercise

// CanFinish reports whether every one of numCourses courses can be taken. Courses are
// numbered 0 to numCourses-1. The pair [a, b] in prerequisites means course b must be
// taken before course a. The courses cannot be finished when the prerequisites form a
// cycle.
func CanFinish(numCourses int, prerequisites [][2]int) bool {
	// Kahn's algorithm: repeatedly take a course with no unmet prerequisites. If every
	// course gets taken, there is no cycle.
	indegree := make([]int, numCourses)
	next := make([][]int, numCourses)
	for _, p := range prerequisites {
		a, b := p[0], p[1]
		next[b] = append(next[b], a)
		indegree[a]++
	}

	var ready []int
	for c := range numCourses {
		if indegree[c] == 0 {
			ready = append(ready, c)
		}
	}

	taken := 0
	for len(ready) > 0 {
		c := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		taken++
		for _, a := range next[c] {
			indegree[a]--
			if indegree[a] == 0 {
				ready = append(ready, a)
			}
		}
	}
	return taken == numCourses
}

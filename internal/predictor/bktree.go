package predictor

// BKTree is a metric-space index for bounded edit-distance search.
// Uses Levenshtein distance as the metric.
type BKTree struct {
	root *bkNode
}

type bkNode struct {
	word     string
	children map[int]*bkNode
}

// NewBKTree creates an empty BK-tree.
func NewBKTree() *BKTree {
	return &BKTree{}
}

// Add inserts a word into the tree.
func (t *BKTree) Add(word string) {
	if t.root == nil {
		t.root = &bkNode{word: word, children: make(map[int]*bkNode)}
		return
	}
	cur := t.root
	for {
		d := levenshtein(word, cur.word)
		if d == 0 {
			return // already present
		}
		child, ok := cur.children[d]
		if !ok {
			cur.children[d] = &bkNode{word: word, children: make(map[int]*bkNode)}
			return
		}
		cur = child
	}
}

// BKMatch is a result from a BK-tree search.
type BKMatch struct {
	Word     string
	Distance int
}

// Search returns all words within maxDist edit distance from query.
func (t *BKTree) Search(query string, maxDist int) []BKMatch {
	if t.root == nil {
		return nil
	}
	var results []BKMatch
	stack := []*bkNode{t.root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		d := levenshtein(query, n.word)
		if d <= maxDist {
			results = append(results, BKMatch{Word: n.word, Distance: d})
		}
		lo, hi := d-maxDist, d+maxDist
		for dist, child := range n.children {
			if dist >= lo && dist <= hi {
				stack = append(stack, child)
			}
		}
	}
	return results
}

// levenshtein computes the Damerau-Levenshtein edit distance between a and b.
// Transpositions of adjacent characters count as a single edit (distance 1),
// so "gti"→"git" is distance 1, not 2.
func levenshtein(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// dp[i][j] = distance between ra[:i] and rb[:j]
	dp := make([][]int, la+1)
	for i := range dp {
		dp[i] = make([]int, lb+1)
	}
	for i := 0; i <= la; i++ {
		dp[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		dp[0][j] = j
	}

	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			dp[i][j] = min3(
				dp[i-1][j]+1,   // deletion
				dp[i][j-1]+1,   // insertion
				dp[i-1][j-1]+cost, // substitution
			)
			// transposition
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				if t := dp[i-2][j-2] + cost; t < dp[i][j] {
					dp[i][j] = t
				}
			}
		}
	}
	return dp[la][lb]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// MaxEditDist returns a sensible maximum edit distance based on query length.
func MaxEditDist(query string) int {
	n := len([]rune(query)) / 3
	if n > 3 {
		return 3
	}
	if n < 1 {
		return 1
	}
	return n
}

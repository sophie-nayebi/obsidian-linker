package pkg

type ACNode struct {
	next   map[byte]*ACNode
	fail   *ACNode
	output int
}

type AhoCorasick struct {
	root     *ACNode
	patterns []string
}

func NewAhoCorasick(patterns []string) *AhoCorasick {
	ac := &AhoCorasick{
		root:     &ACNode{next: make(map[byte]*ACNode), output: -1},
		patterns: patterns,
	}
	ac.root.fail = ac.root
	for i, pattern := range patterns {
		ac.insert(pattern, i)
	}
	ac.buildFailFunctions()
	return ac
}

func (ac *AhoCorasick) insert(pattern string, index int) {
	node := ac.root
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if _, ok := node.next[c]; !ok {
			node.next[c] = &ACNode{next: make(map[byte]*ACNode)}
		}
		node = node.next[c]
	}
	node.output = index
}

func (ac *AhoCorasick) buildFailFunctions() {
	queue := make([]*ACNode, 0, len(ac.root.next))
	for _, child := range ac.root.next {
		child.fail = ac.root
		queue = append(queue, child)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for c, child := range current.next {
			queue = append(queue, child)
			failNode := current.fail
			for failNode != ac.root {
				if _, ok := failNode.next[c]; ok {
					child.fail = failNode.next[c]
					break
				}
				failNode = failNode.fail
			}
			if _, ok := ac.root.next[c]; ok {
				child.fail = ac.root.next[c]
			} else {
				child.fail = ac.root
			}
			if child.fail.output >= 0 {
				child.output = child.fail.output
			}
		}
	}
}

// Search returns all pattern indices found in text.
// Results are returned as [[patternIndex, ...], ...] where each inner slice
// contains the index of the pattern that was matched.
// Only full word matches are returned (word boundaries checked via non-alphanumeric chars).
func (ac *AhoCorasick) Search(text string) [][]int {
	results := [][]int{}
	node := ac.root
	for i := 0; i < len(text); i++ {
		for node != ac.root {
			if _, ok := node.next[text[i]]; ok {
				break
			}
			node = node.fail
		}
		if _, ok := node.next[text[i]]; ok {
			node = node.next[text[i]]
		} else {
			node = ac.root
		}
		n := node
		for n != nil && n.output >= 0 {
			idx := n.output
			pattern := ac.patterns[idx]
			patternLen := len(pattern)

	// Check word boundaries: before and after the pattern
		start := i - patternLen + 1
		end := i

		if isWordBoundary(text, start, patternLen, true) && isWordBoundary(text, end+1, patternLen, false) {
				results = append(results, []int{idx})
			}
			n = n.fail
		}
	}
	return results
}

// isWordBoundary checks if there is a word boundary at the given position.
// For before=true, checks if the character before is non-alphanumeric (or start of string).
// For before=false, checks if the character after is non-alphanumeric (or end of string).
func isWordBoundary(text string, pos int, patternLen int, before bool) bool {
	if before {
		if pos <= 0 {
			return true
		}
		prevChar := text[pos-1]
		return !isWordChar(prevChar)
	}

	// After
	if pos >= len(text) {
		return true
	}
	nextChar := text[pos]
	return !isWordChar(nextChar)
}

// isWordChar returns true if the character is a word character (letter or digit).
func isWordChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

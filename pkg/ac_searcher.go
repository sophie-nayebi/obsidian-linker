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
		root:     &ACNode{next: make(map[byte]*ACNode)},
		patterns: patterns,
	}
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
			results = append(results, []int{n.output})
			n = n.fail
		}
	}
	return results
}

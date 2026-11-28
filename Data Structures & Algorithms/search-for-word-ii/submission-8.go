type Node struct {
	childs map[rune]*Node
	word bool
	text string
}

func newNode() *Node {
	return &Node {
		childs: make(map[rune]*Node),
		word: false,
		text: "",
	}
}

func (n *Node) isIn(r rune) bool {
	_,exists := n.childs[r]
	return exists
}

type Trie struct {
	root *Node
}

func Constructor() Trie {
	return Trie {
		root: newNode(),
	}
}

func (t *Trie) add(word string) {
	curr := t.root
	for _,r := range word {
		if !curr.isIn(r) {
			curr.childs[r] = newNode()
		}
		curr = curr.childs[r]
	}
	curr.word = true
	curr.text = word
}

type Set map[[2]int]struct{}

func newSet() Set {
	return Set{}
}

func (s Set) add(p [2]int) {
	s[p] = struct{}{}
}

func (s Set) remove(p [2]int) {
	if s.isIn(p) {
		delete(s,p)
	}
}

func (s Set) isIn(p [2]int) bool {
	_,exists := s[p]
	return exists
}

func neighbors(n,m,N,M int,visited Set) [][2]int {
	res := [][2]int{}
	for _,p := range [][2]int{ {n-1,m}, {n+1,m}, {n,m-1}, {n,m+1} } {
		if p[0] >= 0 && p[0] < N && p[1] >=0 && p[1] < M {
			if !visited.isIn(p) {
				res = append(res, p)
			}
		}
	}
	return res
}

func findWords(board [][]byte, words []string) []string {
	trie := Constructor()
	for _,word := range words {
		trie.add(word)
	}

	N,M := len(board), len(board[0])
	res := []string{}
	visited := newSet()

	var dfs func(int,int, *Node)
	dfs = func(i,j int, root *Node) {
		r := rune(board[i][j])
		if !root.isIn(r) {
			return
		}

		root = root.childs[r]

		if root.word {
			root.word = false
			res = append(res,root.text)
		}

		visited.add([2]int{i,j})
		for _,neighbor := range neighbors(i,j,N,M,visited) {
			dfs(neighbor[0],neighbor[1],root)
		}
		visited.remove([2]int{i,j})
	}


	for i := range N {
		for j := range M {
			dfs(i,j,trie.root)
		}
	}

	return res
}

type UnionFind struct {
	parents []int
	ranks []int
}

func newUF(n int) UnionFind {
	uf := UnionFind {
		parents: make([]int, n),
		ranks: make([]int, n),
	}
	for i := range n {
		uf.parents[i] = i
		uf.ranks[i] = 1
	}
	return uf
}

func (uf *UnionFind) find(node int) int {
	for node != uf.parents[node] {
		uf.parents[node] = uf.parents[uf.parents[node]]
		node = uf.parents[node]
	}
	return node
}

func (uf *UnionFind) union(node_1 int, node_2 int) bool {
	a := uf.find(node_1)
	b := uf.find(node_2)
	if a == b {
		return false
	}
	if uf.ranks[a] < uf.ranks[b] {
		a,b = b,a
	}

	uf.parents[b] = a
	uf.ranks[a] += uf.ranks[b]
	return true
}

func countComponents(n int, edges [][]int) int {
	uf := newUF(n)
	res := n
	for _, edge := range edges {
		if uf.union(edge[0], edge[1]) {
			res --
		}
	}
	return res
}

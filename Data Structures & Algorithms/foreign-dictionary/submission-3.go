import "slices"

type Status int
const (
	UNVISITED Status = 0
	VISITING Status = 1
	VISITED Status = 2
)

func parseAdjList(words []string) (map[rune][]rune,bool) {
	adj := make( map[rune][]rune )

	for _,word := range words {
		for _,c := range word {
			if _,exists := adj[c]; !exists {
				adj[c] = []rune{}
			}
		}
	}

	for i := 1 ; i < len(words) ; i++ {
		a,b := words[i-1], words[i]
		n := min(len(a), len(b))
		j := 0
		for ; j < n ; j++ {
			u := rune(a[j])
			v := rune(b[j])
			if u != v {
				adj[u] = append(adj[u], v)
				break
			}
		}
		if j == n && len(a) > len(b) {
			return adj, false
		}
	}
	return adj,true
}

func topologicalSort(r rune, adj map[rune][]rune, res *[]rune, status map[rune]Status) bool {
	if status[r] == VISITED {
		return true
	}
	if status[r] == VISITING {
		return false
	}

	status[r] = VISITING
	for _,neighbor := range adj[r] {
		if !topologicalSort(neighbor, adj, res, status) {
			return false
		}
	}
	status[r] = VISITED
	*res = append(*res,r)
	return true
}

func foreignDictionary(words []string) string {
	adj,ok := parseAdjList(words)
	if !ok { return "" }

	res := []rune{}
	status := make(map[rune]Status)

	for r := range adj {
		if !topologicalSort(r, adj, &res, status) {
			return ""
		}
	}
	slices.Reverse(res)
	return string(res)
}

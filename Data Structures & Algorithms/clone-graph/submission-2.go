/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */
func newNode(val int) *Node {
	return &Node {
		Val: val,
		Neighbors: []*Node{},
	}
}

func deepClone(node *Node, visited map[int]*Node) *Node {
	if node == nil {
		return nil
	}
	if n,exists := visited[node.Val]; exists {
		return n
	}

	new_node := newNode(node.Val)
	visited[node.Val] = new_node

	for _,neighbor := range node.Neighbors {
		new_node.Neighbors = append(new_node.Neighbors, deepClone(neighbor, visited))
	}
	return new_node
}

func cloneGraph(node *Node) *Node {
	return deepClone(node, make(map[int]*Node))
}

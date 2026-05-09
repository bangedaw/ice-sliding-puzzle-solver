package core

import "container/heap"

type SearchNode struct{
	State State
	GCost int
	HCost int
	Parent *SearchNode
	Move byte
}

func (n *SearchNode) FCost() int {
	return n.GCost + n.HCost
}

type PQ struct{
	nodes []*SearchNode
	less func(a, b *SearchNode) bool
}

func NewPQByG() *PQ{
	return &PQ{less: func(a, b *SearchNode) bool{
		return a.GCost < b.GCost
	}}
}

func NewPQByH() *PQ{
	return &PQ{less: func(a, b *SearchNode) bool{
		if a.HCost != b.HCost{
			return a.HCost < b.HCost
		}
		return a.GCost < b.GCost
	}}
}

func NewPQByF() *PQ{
	return &PQ{less: func(a, b *SearchNode) bool{
		fa, fb := a.FCost(), b.FCost()
		if fa != fb{
			return fa < fb
		}
		return a.HCost < b.HCost
	}}
}

func (pq *PQ) Len() int {return len(pq.nodes)}
func (pq *PQ) Less(i, j int) bool {return pq.less(pq.nodes[i], pq.nodes[j])}
func (pq *PQ) Swap(i, j int) {pq.nodes[i], pq.nodes[j] = pq.nodes[j], pq.nodes[i]}

func (pq *PQ) Push(x any){
	pq.nodes = append(pq.nodes, x.(*SearchNode))
}

func (pq *PQ) Pop() any{
	old := pq.nodes
	n := len(old)
	x := old[n-1]
	old[n-1] = nil
	pq.nodes = old[:n-1]
	return x
}

func (pq *PQ) PushNode(node *SearchNode) {heap.Push(pq, node)}
func (pq *PQ) PopNode() *SearchNode {return heap.Pop(pq).(*SearchNode)}
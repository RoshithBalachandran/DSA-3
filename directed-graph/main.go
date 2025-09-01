package main

import "fmt"

type GraphMetrix struct {
	metrix [][]int
	n      int
}

func NewMetrix(n int) *GraphMetrix {
	mat := make([][]int, n)
	for i := range mat {
		mat[i] = make([]int, n)
	}
	return &GraphMetrix{metrix: mat, n: n}
}
func (g *GraphMetrix) Addedges(u, v int) {
	g.metrix[u][v] = 1
}

func (g *GraphMetrix) DFS(start int, visted []bool) {
	if visted[start] {
		return
	}
	visted[start] = true
	fmt.Print(start, " ")

	for v := 0; v < g.n; v++ {
		if g.metrix[start][v] == 1 && !visted[v] {
			g.DFS(v, visted)
		}
	}
}
func (g *GraphMetrix) BFS(start int) {
	visited := make([]bool, g.n)
	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		fmt.Print(node, " ")

		for i := 0; i < g.n; i++ {
			if g.metrix[node][i] != 0 && !visited[i] {
				visited[i] = true
				queue = append(queue, i)
			}
		}
	}
}
func main() {

	g := NewMetrix(4)
	g.Addedges(0, 1)
	g.Addedges(0, 2)
	g.Addedges(1, 2)
	g.Addedges(2, 3)

	fmt.Println("Adjecent Metrix :")
	for _, row := range g.metrix {
		fmt.Println(row)
	}

	fmt.Println("DFS from 0:")
	visited := make([]bool, g.n)
	g.DFS(0, visited)

	fmt.Println("\nBFS from 0 :")
	g.BFS(0)
	fmt.Println()
}

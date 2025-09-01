package main

import "fmt"

type GraphList struct {
	adjlist map[int][]int
	n       int
}

func NewGraphList(n int) *GraphList {
	return &GraphList{adjlist: make(map[int][]int), n: n}
}

func (g *GraphList) AddEdges(u, v int) {
	g.adjlist[u] = append(g.adjlist[u], v)
}

func (g *GraphList) DFS(start int, visted []bool) {
	if visted[start] {
		return
	}
	visted[start] = true
	fmt.Print(start, " ")

	for _, v := range g.adjlist[start] {
		if !visted[v] {
			g.DFS(v, visted)
		}
	}
}

func (g *GraphList) BFS(start int) {
	visited := make([]bool, g.n)
	queue := []int{start}
	visited[start] = true

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		fmt.Print(node, " ")

		for _, v := range g.adjlist[node] {
			if !visited[v] {
				visited[v] = true
				queue = append(queue, v)
			}
		}
	}
}

//sending data to quick sort
func (g *GraphList) SortNeibour() {
	for i, v := range g.adjlist {
		g.adjlist[i] = MergeSort(v)
	}
}

//Merge Sort
func MergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}
	mid := len(arr) / 2
	left := MergeSort(arr[mid:])
	right := MergeSort(arr[:mid])
	return Merge(left, right)
}
//merge 
func Merge(left, right []int) []int {

	result := []int{}
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

// Quick sort
// func QuickSort(arr []int) []int {

// 	if len(arr) <= 1 {
// 		return arr
// 	}

// 	piviot := arr[len(arr)/2]
// 	left, right := []int{}, []int{}

// 	for i, v := range arr {
// 		if i == len(arr)/2 {
// 			continue
// 		}
// 		if v < piviot {
// 			left = append(left, v)
// 		} else {
// 			right = append(right, v)
// 		}
// 	}
// 	return append(append(QuickSort(left), piviot), QuickSort(right)...)

// }

func main() {

	g := NewGraphList(12)
	g.AddEdges(7, 6)
	g.AddEdges(6, 2)
	g.AddEdges(6, 4)
	g.AddEdges(4, 1)
	g.AddEdges(1, 6)

	fmt.Println("Adjecency list :")
	for node, neibour := range g.adjlist {
		fmt.Println(node, " -> ", neibour)
	}

	fmt.Println("DFS from 7 :")
	visited := make([]bool, g.n)
	g.DFS(7, visited)

	fmt.Println("\nBFS from 7 :")
	g.BFS(7)
	fmt.Println()

	fmt.Println("Merge  Sort :")
	g.SortNeibour()
	for node, neibour := range g.adjlist {
		fmt.Println(node, " -> ", neibour)
	}
}

package main

import "fmt"

func QuickSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}
	pivot := arr[len(arr)/2]
	left, right := []int{}, []int{}

	for i, v := range arr {
		if i == len(arr)/2 {
			continue
		}
		if v < pivot {
			left = append(left, v)
		} else {
			right = append(right, v)
		}
	}
	return append(append(QuickSort(left), pivot), QuickSort(right)...)
}

func main() {
	arr := []int{50, 30, 10, 90, 70, 60, 40}

	sort := QuickSort(arr)
	fmt.Println(sort)
}
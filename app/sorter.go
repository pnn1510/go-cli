package main

import "fmt"

func selection_sort(seq [6]int, size int) [6]int {
	for i := 0; i < size-1; i++ {
		ptr := i
		for j := i + 1; j < size; j++ {
			if seq[ptr] > seq[j] {
				ptr = j
			}
			tmp := seq[i]
			seq[i] = seq[ptr]
			seq[ptr] = tmp
		}
	}
	return seq
}

func sorter() {
	fmt.Println("Start Simple Sorter")
	sequence := [6]int{1, 2, 4, 5, 6, 3}
	sorted := selection_sort(sequence, len(sequence))
	fmt.Println("Sorted array: ", sorted)
}

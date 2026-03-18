package main

import "fmt"

// Bubble Sort
func bubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

// Binary Search (assumes sorted array)
func binarySearch(arr []int, target int) int {
	low, high := 0, len(arr)-1
	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			return mid
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

// Factorial (recursive)
func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {
	// Bubble Sort
	arr := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Println("Unsorted array:", arr)
	bubbleSort(arr)
	fmt.Println("Sorted array:", arr)

	// Binary Search
	index := binarySearch(arr, 22)
	if index != -1 {
		fmt.Printf("Element 22 found at index %d\n", index)
	} else {
		fmt.Println("Element not found")
	}

	// Factorial
	fmt.Printf("Factorial of 5 is %d\n", factorial(5))
}

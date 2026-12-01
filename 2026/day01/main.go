package main

import (
	"container/heap"
	"math/big"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type item struct {
	num  int
	freq int
}

type MinHeap []item

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i].freq < h[j].freq } // Min-heap by frequency
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(item))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func topKFrequentHeap(nums []int, k int) []int {
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	h := &MinHeap{}
	heap.Init(h)

	for num, freq := range freqMap {
		heap.Push(h, item{num: num, freq: freq})
		if h.Len() > k {
			heap.Pop(h) // Remove the least frequent item
		}
	}

	result := make([]int, k)
	for i := k - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(item).num
	}

	return result
}


type MaxHeap []item

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i].freq > h[j].freq } // Max-heap by frequency
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(item))
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func bottomKFrequentHeap(nums []int, k int) []int {
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	h := &MaxHeap{}
	heap.Init(h)

	for num, freq := range freqMap {
		heap.Push(h, item{num: num, freq: freq})
		if h.Len() > k {
			heap.Pop(h) // Remove the most frequent item
		}
	}

	result := make([]int, k)
	for i := k - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(item).num
	}

	return result
}


func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)	
	}

	lines := strings.Split(
	    strings.TrimSpace(string(data)),
	    "\n",
	)	
        nums := []int{}

	for _, line := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			panic(err)
		}

		nums = append(nums, n)
	}
	
	// fmt.Println(nums)
	k := 3
	top3 := topKFrequentHeap(nums, k)
	res := big.NewInt(1)
	for _, t := range top3 {
		fmt.Println(t)
		res = new(big.Int).Mul(res, big.NewInt(int64(t)))
	}
	
	fmt.Println(res)

	bottom3 := bottomKFrequentHeap(nums, k)
	res = big.NewInt(1)
	for _, t := range bottom3 {
		fmt.Println(t)
		res = new(big.Int).Mul(res, big.NewInt(int64(t)))
	}
	
	fmt.Println(res)

	

}
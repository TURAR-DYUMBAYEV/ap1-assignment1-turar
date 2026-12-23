package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// ErrEmpty indicates that a statistic requires at least one rating.
var ErrEmpty = errors.New("no ratings")

// Mean returns the arithmetic average of the ratings.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}

func sortedCopy(xs []float64) []float64 {
	ys := make([]float64, len(xs))
	copy(ys, xs)
	sort.Float64s(ys)
	return ys
}

// Median returns the middle rating or the average of the two middle ratings.
func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	ys := sortedCopy(xs)
	mid := len(ys) / 2
	if len(ys)%2 == 0 {
		return (ys[mid-1] + ys[mid]) / 2, nil
	}
	return ys[mid], nil
}

// MinMax returns the lowest and highest ratings.
func MinMax(xs []float64) (lo, hi float64, err error) {
	if len(xs) == 0 {
		return 0, 0, ErrEmpty
	}
	lo, hi = xs[0], xs[0]
	for _, x := range xs[1:] {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	return lo, hi, nil
}

// Histogram counts ratings in the range 1 to 5, rounding to whole stars.
func Histogram(xs []float64) [5]int {
	var counts [5]int
	for _, x := range xs {
		if x >= 1 && x <= 5 {
			counts[int(math.Round(x))-1]++
		}
	}
	return counts
}

// TopN returns up to n ratings in descending order, keeping duplicates.
func TopN(xs []float64, n int) []float64 {
	if n <= 0 {
		return []float64{}
	}
	if n > len(xs) {
		n = len(xs)
	}
	ys := sortedCopy(xs)
	top := make([]float64, n)
	for i := range top {
		top[i] = ys[len(ys)-1-i]
	}
	return top
}

func main() {
	ratings := []float64{4.5, 3, 5, 2.5, 4, 5, 3.5, 1, 4.5}
	fmt.Println("ratings:", ratings)
	mean, _ := Mean(ratings)
	median, _ := Median(ratings)
	lo, hi, _ := MinMax(ratings)
	fmt.Printf("mean %.2f, median %.2f, min %g, max %g\n", mean, median, lo, hi)

	counts := Histogram(ratings)
	for stars := 5; stars >= 1; stars-- {
		count := counts[stars-1]
		fmt.Printf("%d stars | %-6s%d\n", stars, strings.Repeat("#", count), count)
	}
	fmt.Println("top 3:", TopN(ratings, 3))
	fmt.Println("top 20:", TopN(ratings, 20))
	fmt.Println("ratings unchanged:", ratings)

	empty := []float64{}
	_, err := Mean(empty)
	fmt.Println("Mean(empty):", err)
	_, err = Median(empty)
	fmt.Println("Median(empty):", err)
	_, _, err = MinMax(empty)
	fmt.Println("MinMax(empty):", err)
}

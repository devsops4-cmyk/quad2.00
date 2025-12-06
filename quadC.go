package main

import (
	"os"
	"strconv"

	"github.com/01-edu/z01"
)

// Import your original function from package piscine
func QuadC(x, y int) {
	if x > 0 && y > 0 {
		if y >= 1 {
			if x >= 1 {
				z01.PrintRune('A')
			}
			for i := 0; i < x-2; i++ {
				z01.PrintRune('B')
			}
			if x > 1 {
				z01.PrintRune('A')
			}
			z01.PrintRune('\n')
		}

		for i := 0; i < y-2; i++ {
			if x >= 1 {
				z01.PrintRune('B')
			}
			for j := 0; j < x-2; j++ {
				z01.PrintRune(' ')
			}
			if x > 1 {
				z01.PrintRune('B')
			}
			z01.PrintRune('\n')
		}

		if y > 1 {
			if x >= 1 {
				z01.PrintRune('C')
			}
			for i := 0; i < x-2; i++ {
				z01.PrintRune('B')
			}
			if x > 1 {
				z01.PrintRune('C')
			}
			z01.PrintRune('\n')
		}
	}
}

func main() {
	if len(os.Args) != 3 {
		return
	}
	x, err1 := strconv.Atoi(os.Args[1])
	y, err2 := strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil {
		return
	}
	QuadC(x, y)
}
package main

import ru "github.com/Styans/rune"

func main() {
	for r := rune('0'); r <= rune('9'); r++ {
		ru.PrintRune(r)
	}
	ru.PrintRune('\n')
}

package main

import "fmt"

func main() {
	const (
		goland = 8000
	)
	var mounth int = 12
	discont := 5
	tolal := goland * discont

	fmt.Println("mounth: ", mounth)
	fmt.Println("discont: ", discont)
	fmt.Println("total: ", tolal)

}

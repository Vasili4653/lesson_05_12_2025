package main

import (
	"fmt"
	"lesson/animal"
)

func main() {
	var c animal.Cat
	c.Name = "Barsik"
	c.Say()

	c2 := animal.Cat{
		Name: "Tom",
	}

	weight, color := c2.Params()

	err := c2.Eat("meat")
	if err != nil {
		//....
		fmt.Println(err)
	}

	err = c2.Eat("candy")

	if err != nil {
		//....
		fmt.Println(err)
	}

	// for
	for range 10 {
		fmt.Println("0")
	}

	for i := range 5 {
		fmt.Println(i)
	}

	arr := [5]int{1, 3, 5, 7, 9}

	for i := range arr {
		fmt.Println(arr[i])
	}

	for _, v := range arr {
		fmt.Println(v)
	}

	for i := 0; i < len(arr); i++ {
		//............
	}

	fmt.Println(c, c2, weight, color)

}

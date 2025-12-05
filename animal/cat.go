package animal

import (
	"errors"
	"fmt"
)

type Cat struct {
	Name string
}

func (c Cat) Say() {
	fmt.Println("meow")
}

func (c Cat) Params() (float64, string) {
	return 3.14, "gray"
}

func (c Cat) Eat(food string) error {
	switch food {
	case "milk", "fish", "meat":
		return nil
	}
	return errors.New("invalid food type")
}

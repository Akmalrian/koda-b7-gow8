package task1

import (
	"errors"
	"fmt"
)

func ProcessNumber(number []int) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Panic : %v\n", r)
		}
	}()
	if number == nil {
		return errors.New("No data Provided")
	}
	if len(number) == 0 {
		panic("empty list provided")
	}

	for _, num := range number {
		result := num * 2
		fmt.Printf("%d * 2 = %d\n", num, result)
	}
	return nil
}

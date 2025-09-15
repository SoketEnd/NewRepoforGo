package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var a string
	fmt.Print("Введите товар: ")
	reader := bufio.NewReader(os.Stdin)
	a, _ = reader.ReadString('\n')

	LowA := strings.ToLower(strings.TrimSpace(a))

	diner := map[string]int{
		"Клавиатура JZ9": 19200,
		"Наушники N45":   9600,
		"Смартфон S10":   55000,
	}

	found := false

	if price, err := strconv.Atoi(LowA); err == nil {
		for key, val := range diner {

			if val == price {
				fmt.Printf("Вы нашли %s, цена %d\n", key, val)
				found = true
				break
			}
		}
	} else {
		for key, val := range diner {
			ToLowKey := strings.ToLower(strings.TrimSpace(key))
			if ToLowKey == LowA {
				fmt.Printf("Вы нашли %s, цена %d\n", key, val)
				found = true
				break
			}
		}

	}

	if !found {
		fmt.Print("Товар не найден")
	}
}

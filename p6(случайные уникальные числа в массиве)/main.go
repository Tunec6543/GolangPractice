package main

import (
	"fmt"
	"math/rand" // Пакет для случайных чисел
	"time"      // Пакет времени
)

func main() {
	var arr [4][5]int            // Массив 4x5
	used := make(map[int]bool)   // Карта для проверки на уникальные числа
	rand.Seed(time.Now().Unix()) // Случайный сид для комбинаций чисел

	for i := 0; i < 4; i++ { // Цикл 1
		for j := 0; j < 5; j++ {
			for {
				num := rand.Intn(100)
				if !used[num] {
					arr[i][j] = num
					used[num] = true
					break
				}
			}
		}
	}
	fmt.Println(arr) // Вывод результата
}

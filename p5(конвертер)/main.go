package main

import "fmt"

func romanToInt(s string) int {
	romanMap := map[byte]int{ // Карта с римскими числами (ключ-символ, значение-целое)
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}
	result := 0
	n := len(s) // Возвращает целое число

	for i := 0; i < n; i++ { // Итерируемся по строке (слайсу байт)
		currentVal := romanMap[s[i]] // Текущее значение

		// Проверка на вычитание
		if i+1 < n && romanMap[s[i+1]] > currentVal { // Если следующий символ больше
			result -= currentVal // Вычитаем
		} else {
			result += currentVal // Иначе прибавляем
		}
	}

	return result // Вернуть результат
}

func main() {
	// Тестирование
	test1 := "MDII"
	test2 := "LVIII"

	fmt.Printf("Римские %s -> Арабские %d\n", test1, romanToInt(test1))
	fmt.Printf("Римские %s -> Арабские %d\n", test2, romanToInt(test2))
}

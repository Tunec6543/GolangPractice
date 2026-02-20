package main

import "fmt"

type queue struct {
	s         []any // Слайс для хранения данных
	low, high int   // Индексы: low — откуда берем, high — куда кладем
	size      int   // Текущее количество элементов в очереди
}

func newQueue(size int) *queue {
	return &queue{
		s:    make([]any, size),
		size: 0, // В начале элементов 0
		low:  0, // Начинаем с нулевого индекса
		high: 0, // И кладем в нулевой
	}
}

func push(q *queue, v any) { // push — добавляем в конец очереди
	if q.size == len(q.s) { // Проверка на переполнение: если количество элементов равно размеру слайса
		fmt.Println("Очередь переполнена!")
		return
	}

	q.s[q.high] = v                  // Кладем значение в "хвост"
	q.high = (q.high + 1) % len(q.s) // Кольцевой сдвиг (чтобы использовать место в начале, если оно освободилось)
	q.size++                         // Увеличиваем счетчик элементов
}

func pop(q *queue) any { // pop — забираем из начала очереди
	if q.size == 0 {
		fmt.Println("Очередь пуста!")
		return nil
	}

	v := q.s[q.low]                // Берем значение из "головы"
	q.s[q.low] = nil               // Очищаем для сборщика мусора
	q.low = (q.low + 1) % len(q.s) // Сдвигаем голову вперед (тоже по кольцу)
	q.size--                       // Уменьшаем счетчик
	return v                       // Возвращается значение
}

func main() {
	defer fmt.Println("Работа с очередью завершена")

	myQueue := newQueue(3) // Очередь из 3
	// Запихиваем клиентов
	push(myQueue, "Клиент 1")
	push(myQueue, "Клиент 2")
	push(myQueue, "Клиент 3")
	push(myQueue, "Клиент 4")
	// Обслуживаем
	fmt.Println("Обслужили:", pop(myQueue))
	fmt.Println("Обслужили:", pop(myQueue))
	fmt.Println("Обслужили:", pop(myQueue))
}

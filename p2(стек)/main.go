package main

import "fmt"

type stack struct {
	s    []any // Слайс — динамическое хранилище
	head int   // Индекс самого верхнего элемента
}

func newStack(size int) *stack { // newStack создает новый стек.
	return &stack{
		s:    make([]any, size), // Используется make, чтобы заранее выделить память (capacity).
		head: -1,                // -1 означает, что стек пуст
	}
}

func push(s *stack, v any) { // push — добавление значения
	if s.head == len(s.s)-1 { // Проверка на переполнение (сравниние головы с длиной слайса)
		fmt.Println("Стек переполнен")
		return
	}
	s.head++        // Сдвигаем указатель вверх
	s.s[s.head] = v // Кладём значение в "ячейку"
}

func pop(s *stack) any { // pop — получение и УДАЛЕНИЕ значения
	if s.head == -1 { // Сравнение (если пусто)
		fmt.Println("Стек пуст")
		return nil // Возвращается нулевое значение
	}
	value := s.s[s.head] // Используем теорию слайсов: берем элемент по индексу head
	s.s[s.head] = nil    // Чистим за собой
	s.head--             // Опускаем голову ниже
	return value         // Возвращается значение
}

func peek(s *stack) any { // peek — просто посмотреть на верхний элемент (без удаления)
	if s.head == -1 { // Сравнение (если пусто)
		return nil // Возвращается нулевое значение
	}
	return s.s[s.head] // Возвращается верхний элемент
}

func main() {
	st := newStack(5)                               // Стек на 5
	defer fmt.Println("Работа со стеком завершена") // Выполняется данная команда в последнюю очередь благодарая defer

	push(st, "Первый")
	push(st, "Второй")
	push(st, "Третий")
	push(st, "Четвёртый")
	push(st, "Пятый")

	fmt.Println("На вершине сейчас:", peek(st))
	fmt.Println("Забрали:", pop(st))
}

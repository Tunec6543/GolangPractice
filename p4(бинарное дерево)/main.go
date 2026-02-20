package main

import "fmt"

type tree struct { // tree - структура бинарного дерева поиска
	head *node // указатель на корневой узел
}

type node struct { // node - узел дерева
	left, right *node // указатели на левого и правого потомков
	v           int   // значение узла
}

func newTree() *tree { // newTree - создает новое пустое дерево
	return &tree{}
}

func add(t *tree, v int) { // add - добавляет значение в дерево
	if t.head == nil { // если дерево пустое
		t.head = &node{v: v} // создаем корневой узел
		return
	}
	addNode(t.head, v) // рекурсивно добавляем в существующее дерево
}

func addNode(n *node, v int) { // addNode - рекурсивно ищет место для вставки нового значения
	if v < n.v { // идем в левое поддерево
		if n.left == nil {
			n.left = &node{v: v} // место найдено
		} else {
			addNode(n.left, v) // продолжаем поиск
		}
	} else if v > n.v { // идем в правое поддерево
		if n.right == nil {
			n.right = &node{v: v} // место найдено
		} else {
			addNode(n.right, v) // продолжаем поиск
		}
	}
	// если v == n.v - дубликат, игнорируем
}

func values(t *tree) []int { // values - возвращает отсортированный срез значений дерева
	var res []int
	inOrder(t.head, &res) // запускаем обход
	return res
}

func inOrder(n *node, res *[]int) { // inOrder - рекурсивный симметричный обход (лево-корень-право)
	if n == nil {
		return
	}
	inOrder(n.left, res)     // обходим левое поддерево
	*res = append(*res, n.v) // добавляем текущий узел
	inOrder(n.right, res)    // обходим правое поддерево
}

func main() {
	t := newTree() // Новое дерево
	// Заполняем случайными числами
	add(t, 20)
	add(t, 10)
	add(t, 30)
	add(t, 5)
	add(t, 15)

	fmt.Println("Отсортированные числа из дерева:", values(t)) // Выводим результат
}

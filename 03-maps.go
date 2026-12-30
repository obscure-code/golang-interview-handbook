package main

import (
	"fmt"
	"sort"
)

func main() {

	// ==========================================
	// 1. СОЗДАНИЕ MAP
	// ==========================================

	// Способ 1: make
	users := make(map[int]string)

	// Способ 2: литерал
	ages := map[string]int{
		"Alex": 30,
		"John": 25,
		"Mike": 35,
	}

	// Способ 3: make с предварительной capacity
	// Второй аргумент — подсказка о предполагаемом количестве элементов.
	scores := make(map[string]int, 100)

	fmt.Println(users, ages, scores)

	// ==========================================
	// 2. ДОБАВЛЕНИЕ И ИЗМЕНЕНИЕ ЭЛЕМЕНТОВ
	// ==========================================

	ages["Kate"] = 28
	ages["John"] = 26 // Если ключ существует, значение перезаписывается.

	fmt.Println(ages)

	// ==========================================
	// 3. ПОЛУЧЕНИЕ ЗНАЧЕНИЯ
	// ==========================================

	fmt.Println("\033[1;32m3. ПОЛУЧЕНИЕ ЗНАЧЕНИЯ\033[0m")

	age := ages["John"]
	fmt.Println(age) // 26

	// Если ключ отсутствует, возвращается zero value типа значения.
	missing := ages["Unknown"]
	fmt.Println(missing) // 0

	// ==========================================
	// 4. ПРОВЕРКА СУЩЕСТВОВАНИЯ КЛЮЧА
	// ==========================================

	age, ok := ages["John"]

	if ok {
		fmt.Println("Found:", age)
	} else {
		fmt.Println("Not found")
	}

	// Важно: ok позволяет отличить отсутствующий ключ
	// от существующего ключа со значением zero value.

	values := map[string]int{
		"zero": 0,
	}

	value, exists := values["zero"]
	fmt.Println(value, exists) // 0 true

	value, exists = values["missing"]
	fmt.Println(value, exists) // 0 false

	// ==========================================
	// 5. УДАЛЕНИЕ ЭЛЕМЕНТОВ
	// ==========================================

	delete(ages, "Kate")

	fmt.Println(ages)

	// Удаление несуществующего ключа безопасно.
	delete(ages, "Unknown")

	// ==========================================
	// 6. ДЛИНА MAP
	// ==========================================

	fmt.Println(len(ages))

	// ==========================================
	// 7. ОБХОД MAP ЧЕРЕЗ RANGE
	// ==========================================

	for key, value := range ages {
		fmt.Println(key, value)
	}

	// Только ключи.
	for key := range ages {
		fmt.Println(key)
	}

	// Только значения.
	for _, value := range ages {
		fmt.Println(value)
	}

	// ВАЖНО: порядок обхода map не гарантирован.
	// Не рассчитывай на порядок добавления элементов.

	// ==========================================
	// 8. СОРТИРОВКА КЛЮЧЕЙ
	// ==========================================

	numbers := map[int]string{
		3: "three",
		1: "one",
		2: "two",
	}

	keys := make([]int, 0, len(numbers))

	for key := range numbers {
		keys = append(keys, key)
	}

	sort.Ints(keys)

	for _, key := range keys {
		fmt.Println(key, numbers[key])
	}

	// ==========================================
	// 9. NIL MAP
	// ==========================================

	var nilMap map[string]int

	fmt.Println(nilMap == nil) // true
	fmt.Println(len(nilMap))   // 0

	// Читать из nil map можно.
	fmt.Println(nilMap["key"]) // 0

	// Удалять из nil map можно.
	delete(nilMap, "key")

	// НО записывать нельзя:
	// nilMap["key"] = 10 // panic: assignment to entry in nil map

	// Перед записью нужно инициализировать:
	nilMap = make(map[string]int)
	nilMap["key"] = 10

	// ==========================================
	// 10. MAP ПЕРЕДАЁТСЯ В ФУНКЦИЮ
	// ==========================================

	// Map передаётся по значению.
	// Но копия map содержит ссылку на внутреннюю структуру данных.
	// Поэтому изменения элементов видны снаружи.

	changeMap := func(m map[string]int) {
		m["Alex"] = 100
		m["John"] = 200
	}

	data := map[string]int{
		"Alex": 10,
		"John": 20,
	}

	changeMap(data)

	fmt.Println(data) // map[Alex:100 John:200]

	// ==========================================
	// 11. ПРИСВАИВАНИЕ ОДНОЙ MAP ДРУГОЙ
	// ==========================================

	first := map[string]int{
		"A": 1,
		"B": 2,
	}

	second := first

	second["A"] = 999

	fmt.Println(first["A"]) // 999

	// Обе переменные работают с одной внутренней map.
	// Это не копирование всех элементов.

	// ==========================================
	// 12. КАК СКОПИРОВАТЬ MAP
	// ==========================================

	original := map[string]int{
		"A": 1,
		"B": 2,
	}

	copied := make(map[string]int, len(original))

	for key, value := range original {
		copied[key] = value
	}

	copied["A"] = 999

	fmt.Println(original["A"]) // 1
	fmt.Println(copied["A"])   // 999

	// Это поверхностное копирование (shallow copy).
	// Если значения — указатели, слайсы или другие map,
	// вложенные данные автоматически не копируются.

	// ==========================================
	// 13. КАКИЕ ТИПЫ МОГУТ БЫТЬ КЛЮЧАМИ
	// ==========================================

	// Ключ должен поддерживать сравнение == и !=.
	// Такие типы называются comparable.

	// Числа.
	mapInt := map[int]string{
		1: "one",
	}

	// Строки.
	mapString := map[string]int{
		"name": 10,
	}

	// Булевы значения.
	mapBool := map[bool]string{
		true: "yes",
	}

	// Массивы.
	mapArray := map[[2]int]string{
		[2]int{1, 2}: "array",
	}

	// Структуры, если все их поля comparable.
	type User struct {
		ID   int
		Name string
	}

	mapStruct := map[User]string{
		{ID: 1, Name: "Alex"}: "admin",
	}

	fmt.Println(mapInt, mapString, mapBool, mapArray, mapStruct)

	// НЕЛЬЗЯ использовать в качестве ключей:
	// map[[]int]string{}         // slice
	// map[map[string]int]string{} // map
	// map[func()]string{}        // function

	// Но можно использовать указатели.
	mapPointer := map[*int]string{}

	x := 10
	mapPointer[&x] = "value"

	fmt.Println(mapPointer[&x])

	// ==========================================
	// 14. MAP СО СЛОЖНЫМИ ЗНАЧЕНИЯМИ
	// ==========================================

	// Map со значениями-slice.
	groups := map[string][]int{
		"first":  {1, 2, 3},
		"second": {4, 5},
	}

	groups["first"] = append(groups["first"], 4)

	fmt.Println(groups)

	// Map со значениями-другими map.
	nested := map[string]map[string]int{
		"user1": {
			"age":   30,
			"score": 100,
		},
	}

	nested["user1"]["age"] = 31

	// Для отсутствующего вложенного map сначала нужна инициализация.
	nested["user2"] = make(map[string]int)
	nested["user2"]["age"] = 25

	fmt.Println(nested)

	// ==========================================
	// 15. MAP КАК МНОЖЕСТВО (SET)
	// ==========================================

	// В Go нет встроенного типа Set.
	// Обычно используют map[T]struct{}.

	set := make(map[string]struct{})

	set["PHP"] = struct{}{}
	set["Go"] = struct{}{}
	set["Python"] = struct{}{}

	// Проверка наличия.
	_, exists = set["Go"]
	fmt.Println(exists) // true

	// Удаление.
	delete(set, "PHP")

	fmt.Println(len(set))

	// struct{} занимает 0 байт как значение.

	// ==========================================
	// 16. MAP С COUNTER (ПОДСЧЁТ ЧАСТОТЫ)
	// ==========================================

	words := []string{"go", "php", "go", "python", "php", "go"}

	counter := make(map[string]int)

	for _, word := range words {
		counter[word]++
	}

	fmt.Println(counter)
	// map[go:3 php:2 python:1]

	// Интересный момент:
	// Если ключ отсутствует, counter[word] возвращает 0.
	// Поэтому можно сразу увеличивать значение.

	// ==========================================
	// 17. CLEAR — ОЧИСТКА MAP
	// ==========================================

	cache := map[string]int{
		"A": 1,
		"B": 2,
	}

	clear(cache)

	fmt.Println(len(cache)) // 0

	// clear доступна начиная с Go 1.21.
	// При этом сама map остаётся инициализированной.

	// ==========================================
	// 18. MAP НЕ ПОДДЕРЖИВАЕТ СРАВНЕНИЕ
	// ==========================================

	m1 := map[string]int{"A": 1}

	// Нельзя:
	// fmt.Println(m1 == m2) // compile error

	// Можно сравнить только с nil.
	fmt.Println(m1 == nil) // false

	// ==========================================
	// 19. УДАЛЕНИЕ И ДОБАВЛЕНИЕ ВО ВРЕМЯ RANGE
	// ==========================================

	items := map[int]string{
		1: "one",
		2: "two",
		3: "three",
	}

	for key := range items {
		if key == 2 {
			delete(items, key)
		}
	}

	fmt.Println(items)

	// Удалять элементы во время обхода разрешено.
	// Добавление во время обхода разрешено, но нет гарантии,
	// будут ли новые элементы посещены в текущем range.

	// ==========================================
	// 20. MAP И УКАЗАТЕЛИ
	// ==========================================

	// Нельзя получить адрес элемента map напрямую.

	// m := map[string]int{"A": 1}
	// ptr := &m["A"] // compile error

	// Если нужен указатель на значение, можно хранить указатели.
	pointers := map[string]*int{}

	number := 100
	pointers["A"] = &number

	*pointers["A"] = 200

	fmt.Println(number) // 200

}

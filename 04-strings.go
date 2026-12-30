package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {

	// ==========================================
	// 1. СОЗДАНИЕ СТРОК
	// ==========================================

	s1 := "Hello Go"

	// Raw string literal — обратные кавычки.
	// Escape-последовательности не обрабатываются.
	s2 := `Hello
	World
	\t \n`

	// Пустая строка.
	var s3 string
	fmt.Println(s3 == "") // true
	fmt.Println(s1, s2)

	// ==========================================
	// 2. ДЛИНА СТРОКИ
	// ==========================================

	s := "Hello"

	fmt.Println(len(s)) // 5 — количество байтов

	// Для ASCII количество байтов совпадает с количеством символов.
	// Для Unicode это не всегда так.
	russian := "Привет"

	fmt.Println(len(russian))                    // 12
	fmt.Println(utf8.RuneCountInString(russian)) // 6

	// ==========================================
	// 3. ИНДЕКСАЦИЯ СТРОКИ
	// ==========================================

	word := "Hello"

	fmt.Println(word[0])        // 72 — ASCII-код H
	fmt.Printf("%c\n", word[0]) // H
	fmt.Printf("%T\n", word[0]) // uint8

	// Индексация возвращает байт, а не символ.
	// word[0] = 'h' // compile error: string immutable

	// ==========================================
	// 4. ОБХОД СТРОКИ ЧЕРЕЗ RANGE
	// ==========================================

	text := "Привет"

	for i, r := range text {
		fmt.Println(i, r, string(r))
	}

	// i — индекс первого байта руны.
	// r — rune (Unicode code point).

	// ==========================================
	// 5. ОБХОД ПО БАЙТАМ
	// ==========================================

	for i := 0; i < len(text); i++ {
		fmt.Printf("%d: %d\n", i, text[i])
	}

	// ==========================================
	// 6. ПРЕОБРАЗОВАНИЕ STRING И []BYTE
	// ==========================================

	str := "Hello"

	bytes := []byte(str)

	bytes[0] = 'h'

	fmt.Println(string(bytes)) // hello
	fmt.Println(str)           // Hello

	// ==========================================
	// 7. ПРЕОБРАЗОВАНИЕ STRING И []RUNE
	// ==========================================

	word = "Привет"

	runes := []rune(word)

	fmt.Println(len(runes)) // 6

	runes[0] = 'п'

	fmt.Println(string(runes)) // привет

	// ==========================================
	// 8. КОНКАТЕНАЦИЯ СТРОК
	// ==========================================

	first := "Hello"
	second := "Go"

	result := first + " " + second

	fmt.Println(result) // Hello Go

	// +=
	first += " World"

	fmt.Println(first)

	// ==========================================
	// 9. СРАВНЕНИЕ СТРОК
	// ==========================================

	a := "apple"
	b := "banana"

	fmt.Println(a == b) // false
	fmt.Println(a != b) // true
	fmt.Println(a < b)  // true
	fmt.Println(a > b)  // false

	// Сравнение лексикографическое по байтам.
	// Регистр имеет значение.

	fmt.Println("Go" == "go") // false

	// ==========================================
	// 10. ПРОВЕРКА ПУСТОЙ СТРОКИ
	// ==========================================

	value := ""

	if value == "" {
		fmt.Println("Empty")
	}

	// ==========================================
	// 11. ПОИСК ПОДСТРОКИ
	// ==========================================

	str = "Hello World"

	fmt.Println(strings.Contains(str, "World")) // true
	fmt.Println(strings.Contains(str, "Go"))    // false

	// Индекс первого вхождения.
	fmt.Println(strings.Index(str, "World")) // 6

	// Индекс последнего вхождения.
	fmt.Println(strings.LastIndex("banana", "a")) // 5

	// Проверка префикса.
	fmt.Println(strings.HasPrefix(str, "Hello")) // true

	// Проверка суффикса.
	fmt.Println(strings.HasSuffix(str, "World")) // true

	// ==========================================
	// 12. ЗАМЕНА
	// ==========================================

	str = "Hello World World"

	fmt.Println(strings.Replace(str, "World", "Go", 1))
	// Hello Go World

	fmt.Println(strings.ReplaceAll(str, "World", "Go"))
	// Hello Go Go

	// ==========================================
	// 13. РАЗДЕЛЕНИЕ СТРОКИ
	// ==========================================

	csv := "apple,banana,orange"

	parts := strings.Split(csv, ",")

	fmt.Println(parts)
	// [apple banana orange]

	// Разделение с ограничением количества частей.
	fmt.Println(strings.SplitN(csv, ",", 2))
	// [apple banana,orange]

	// ==========================================
	// 14. ОБЪЕДИНЕНИЕ СТРОК
	// ==========================================

	items := []string{"Go", "PHP", "Python"}

	fmt.Println(strings.Join(items, ", "))
	// Go, PHP, Python

	// ==========================================
	// 15. УДАЛЕНИЕ ПРОБЕЛОВ
	// ==========================================

	str = "   Hello Go   "

	fmt.Println(strings.TrimSpace(str))
	// Hello Go

	fmt.Println(strings.Trim(str, " "))
	fmt.Println(strings.TrimLeft(str, " "))
	fmt.Println(strings.TrimRight(str, " "))

	// Удаление заданного префикса и суффикса.
	fmt.Println(strings.TrimPrefix("Hello Go", "Hello "))
	fmt.Println(strings.TrimSuffix("Hello Go", " Go"))

	// ==========================================
	// 16. ИЗМЕНЕНИЕ РЕГИСТРА
	// ==========================================

	str = "Hello Go"

	fmt.Println(strings.ToLower(str)) // hello go
	fmt.Println(strings.ToUpper(str)) // HELLO GO

	// ==========================================
	// 17. ПОВТОРЕНИЕ СТРОКИ
	// ==========================================

	fmt.Println(strings.Repeat("Go ", 3))
	// Go Go Go

	// ==========================================
	// 18. ПРЕОБРАЗОВАНИЕ ЧИСЕЛ В СТРОКИ
	// ==========================================

	number := 123

	str = strconv.Itoa(number)

	fmt.Println(str)        // "123"
	fmt.Printf("%T\n", str) // string

	// ==========================================
	// 19. ПРЕОБРАЗОВАНИЕ СТРОКИ В ЧИСЛО
	// ==========================================

	str = "123"

	n, err := strconv.Atoi(str)

	if err == nil {
		fmt.Println(n + 10) // 133
	}

	// ParseInt с указанием системы счисления и битности.
	num, err := strconv.ParseInt("1010", 2, 64)

	if err == nil {
		fmt.Println(num) // 10
	}

	// ParseFloat.
	f, err := strconv.ParseFloat("3.14", 64)

	if err == nil {
		fmt.Println(f)
	}

	// ==========================================
	// 20. ПРОВЕРКА UTF-8
	// ==========================================

	str = "Привет"

	fmt.Println(utf8.ValidString(str)) // true

	// ==========================================
	// 21. РАБОТА С UNICODE
	// ==========================================

	fmt.Println(unicode.IsLetter('A')) // true
	fmt.Println(unicode.IsDigit('5'))  // true
	fmt.Println(unicode.IsSpace(' '))  // true
	fmt.Println(unicode.IsUpper('A'))  // true
	fmt.Println(unicode.IsLower('a'))  // true

	// ==========================================
	// 22. СОРТИРОВКА СТРОК
	// ==========================================

	names := []string{"John", "Alex", "Mike"}

	sort.Strings(names)

	fmt.Println(names) // [Alex John Mike]

	// ==========================================
	// 23. ПЕРЕВОРОТ СТРОКИ ПО РУНАМ
	// ==========================================

	str = "Привет"

	runes = []rune(str)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	fmt.Println(string(runes)) // тевирП

	// ==========================================
	// 24. BUILDER — ЭФФЕКТИВНАЯ КОНКАТЕНАЦИЯ
	// ==========================================

	var builder strings.Builder

	builder.WriteString("Hello")
	builder.WriteString(" ")
	builder.WriteString("Go")

	fmt.Println(builder.String()) // Hello Go

	// ==========================================
	// 25. STRINGS.CUT
	// ==========================================

	str = "name=Alex"

	before, after, found := strings.Cut(str, "=")

	fmt.Println(before) // name
	fmt.Println(after)  // Alex
	fmt.Println(found)  // true

	// ==========================================
	// 26. СРАВНЕНИЕ БЕЗ УЧЁТА РЕГИСТРА
	// ==========================================

	fmt.Println(strings.EqualFold("Go", "GO")) // true

	// ==========================================
	// 27. ПОВТОРЯЮЩИЕСЯ ПРОБЕЛЫ
	// ==========================================

	str = "Hello    Go   World"

	fmt.Println(strings.Fields(str)) // [Hello Go World]
}

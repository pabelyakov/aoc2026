# Advent of Code 2026

Решение [Advent of Code 2026](https://adventofcode.com/2026) на Go.

## Структура

```
main.go                      # точка входа, запуск конкретного дня
inputs/                      # реальные input'ы дней
  day01.txt
internal/input/input.go      # чтение input-файлов (Read, Lines)
internal/day01/              # решение дня
  day01.go                   # Part1 / Part2
  day01_test.go              # юнит-тесты
  testdata/                  # тестовые input'ы (игнорируются go-инструментами)
    input.txt
```

## Запуск

```bash
# собрать
go build ./...

# запустить все дни
go run .

# запустить конкретный день
go run . 1

# запустить все тесты
go test ./...

# запустить тесты одного дня
go test ./internal/day01/
```

## Как добавить новый день

1. Создай директорию `internal/dayNN/` (например `internal/day02/`).
2. Положи реальный input в `inputs/dayNN.txt`.
3. Положи тестовый input в `internal/dayNN/testdata/input.txt`.
4. Создай `dayNN.go`:

```go
package day02

type Day struct{}

func (Day) Part1(input string) int {
	return 0
}

func (Day) Part2(input string) int {
	return 0
}
```

4. Создай `dayNN_test.go`:

```go
package day02

import (
	"testing"

	"aoc2026/internal/input"
)

func TestPart1(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got := (Day{}).Part1(data); got != 0 {
		t.Fatalf("Part1 = %d", got)
	}
}

func TestPart2(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got := (Day{}).Part2(data); got != 0 {
		t.Fatalf("Part2 = %d", got)
	}
}
```

5. Зарегистрируй день в `main.go`:

```go
import "aoc2026/internal/day02"

var days = map[int]Day{
	1: day01.Day{},
	2: day02.Day{},
}
```

6. Проверь: `go test ./...` и `go run . 2`.

## Полезные хелперы в `internal/input`

```go
input.Read("inputs/day01.txt")          // string — весь файл без хвостового \n
input.Lines("inputs/day01.txt")         // []string — файл, разбитый по строкам
input.Read("testdata/input.txt")        // в тестах путь относительно пакета
```

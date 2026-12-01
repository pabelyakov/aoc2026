# Advent of Code 2026

Решение [Advent of Code 2026](https://adventofcode.com/2026) на Go.

## Запуск

```bash
# собрать
go build ./...

# запустить все дни последовательно
go run .

# запустить конкретный день
go run . 1

# запустить все тесты
go test ./...

# запустить тесты одного дня
go test ./internal/days/day01/
```

## Добавление нового дня

1. Создать пакет `internal/days/dayNN/`.
2. Положить реальный input в `inputs/dayNN.txt`.
3. Положить тестовый input в `internal/days/dayNN/testdata/input.txt`.
4. Создать `internal/days/dayNN/dayNN.go`:
5. Создать `internal/days/dayNN/dayNN_test.go`:
6. Добавить день в `main.go` в `days`
7. Проверь: `go test ./...` и `go run . NN`.

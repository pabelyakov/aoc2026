# Advent of Code 2026 (C#)

Решение Advent of Code 2026 на C# с использованием пакета
[`AdventOfCodeSupport`](https://www.nuget.org/packages/AdventOfCodeSupport).

## Структура

```
AoC2026/
├── Program.cs            # точка входа
└── 2026/
    ├── Day01.cs          # решение дня
    ├── Day02.cs          # ...
    └── Inputs/
        ├── 01.txt        # инпут дня 1
        ├── Sample01.txt  # пример из условия
        └── Sample01P2.txt # пример для части 2 (если отличается)
```

## Добавление нового дня

1. Создай класс `DayXX.cs` в папке `2026/` с namespace
   `AoC2026._2026`:

```csharp
using AdventOfCodeSupport;

namespace AoC2026._2026;

public class DayXX : AdventBase
{
    protected override object InternalPart1()
    {
        return 42;
    }

    protected override object InternalPart2()
    {
        return "answer";
    }
}
```

Год и день парсятся автоматически из имени класса и namespace:
`2026` — из сегмента namespace, `XX` — из имени класса.

2. Положи инпут в `2026/Inputs/XX.txt`. Опционально — `SampleXX.txt`
   (и `SampleXXP2.txt`, если пример для части 2 другой).

## Запуск

Запускать нужно **из папки проекта** (пакет ищет `.csproj`, поднимаясь
от текущей директории):

```bash
cd AoC2026
dotnet run            # самый последний день
dotnet run -- 3       # конкретный день
```

## Полезные возможности

- `Input.Text` — весь инпут строкой, `Input.Lines` — по строкам,
  `Input.Blocks` — по блокам (разделены пустой строкой).
- Проверка на примерах (бросает исключение при несовпадении):

```csharp
day.Part1Sample(6).Part2Sample(3);
```

- Бенчмарк (запускать в Release):

```csharp
day.Benchmark();
```

- Скачивание инпута и отправка ответов. Сначала задай session-cookie:

```bash
dotnet user-secrets init
dotnet user-secrets set "session" "<cookie>"
```

```csharp
await day.DownloadInputAsync();   // скачать инпут
await day.SubmitPart1Async();     // отправить ответ
await day.CheckPart1Async();      // сверить с ранее принятым ответом
```

Cookie берётся на `adventofcode.com`: DevTools → Application → Cookies →
значение `session`.

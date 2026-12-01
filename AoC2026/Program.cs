using AdventOfCodeSupport;

var solutions = new AdventSolutions();

var day = args.Length > 0
    ? solutions.GetDay(2026, int.Parse(args[0]))
    : solutions.GetMostRecentDay();

//day.Part1Sample(186276).Part2Sample(1);
day.Part1().Part2();

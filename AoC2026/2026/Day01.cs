using AdventOfCodeSupport;

namespace AoC2026._2026;

public class Day01 : AdventBase
{
    protected override object InternalPart1()
    {
        var numbers = Input.Lines.Where(l => l.Length > 0).Select(int.Parse);
        var counts = new Dictionary<int, int>();
        foreach (int num in numbers)
        {
            if (counts.ContainsKey(num))
            {
                counts[num]++;
            } else
            {
                counts[num] = 1;
            }
        }
        var sortedCounts = counts.OrderByDescending(pair => pair.Value).ToList();
        var result = sortedCounts[0].Key * sortedCounts[1].Key * sortedCounts[2].Key;
        return result;
    }

    protected override object InternalPart2()
    {
        var numbers = Input.Lines.Where(l => l.Length > 0).Select(int.Parse);
        var counts = new Dictionary<int, int>();
        foreach (int num in numbers)
        {
            if (counts.ContainsKey(num))
            {
                counts[num]++;
            } else
            {
                counts[num] = 1;
            }
        }
        var sortedCounts = counts.OrderBy(pair => pair.Value).ToList();
        var result = sortedCounts[0].Key * sortedCounts[1].Key * sortedCounts[2].Key;
        return result;
    }
}

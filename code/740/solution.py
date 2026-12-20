def solve(n):
    dp = {(n, 0): 1.0}
    for r in range(n, 1, -1):
        after = {}
        for (pairs, singles), prob in dp.items():
            for own, people in enumerate((r - pairs - singles, singles, pairs)):
                if not people:
                    continue
                a = pairs - (own == 2)
                b = singles - (own == 1)
                eligible = 2*r - own
                c = eligible - 2*a - b
                unit = prob * people / r * 2 / (eligible * (eligible - 1))
                # Unordered pairs of eligible slips.
                for i, j, ways in (
                    (a, b, c*(c-1)//2),
                    (a, b-1, b*c),
                    (a, b-2, b*(b-1)//2),
                    (a-1, b+1, 2*a*c),
                    (a-1, b, a + 2*a*b),
                    (a-2, b+2, 2*a*(a-1)),
                ):
                    if ways:
                        after[i, j] = after.get((i, j), 0.0) + ways * unit
        dp = after
    return 1 - dp.get((0, 0), 0.0)


if __name__ == "__main__":
    print(f"{solve(100):.10f}")

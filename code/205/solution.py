def distribution(dice, sides):
    ways = [1]
    for _ in range(dice):
        result = [0] * (len(ways) + sides)
        for score, count in enumerate(ways):
            for face in range(1, sides + 1):
                result[score + face] += count
        ways = result
    return ways


if __name__ == "__main__":
    peter = distribution(9, 4)
    colin = distribution(6, 6)
    wins = lower = 0
    for p, c in zip(peter, colin):
        wins += p * lower  # Add equal scores only after counting wins.
        lower += c
    print(f"{wins / (4**9 * 6**6):.7f}")

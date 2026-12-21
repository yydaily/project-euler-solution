def solve(red, black):
    if red % 2:
        return 0.0
    red_wins = 1.0
    for x in range(red, red + 2*black, 2):
        red_wins *= x / (x+1)
    return 1 - red_wins


if __name__ == "__main__":
    print(f"{solve(24690, 12345):.10f}")

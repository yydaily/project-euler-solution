def solve(days):
    good = 1.0
    total = 0.0
    for r in range(1, days+1):
        if 2*r > days:
            good = 0.0
        else:
            good *= ((days-2*r+2)*(days-2*r+1)
                     / ((days-r+1)*(days-r)))
        total += (1-good)*days/r
    return total


if __name__ == "__main__":
    print(f"{solve(10000):.4f}")

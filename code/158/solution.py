def solve():
    best = 0
    choose = 1
    for n in range(1, 27):
        choose = choose * (27 - n) // n
        # Split into two decreasing runs, excluding all n+1 decreasing cuts.
        best = max(best, choose * (2**n - n - 1))
    return best


if __name__ == "__main__":
    print(solve())

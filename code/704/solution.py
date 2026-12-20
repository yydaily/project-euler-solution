def solve(n):
    total = 0
    power = 2
    while power <= n+1:
        total += n+2-power-(n+1)//power
        power *= 2
    return total


if __name__ == "__main__":
    print(solve(10**16))

def solve(n):
    fib = [1, 2]
    sums = [1, 3]
    while fib[-1]+fib[-2] <= n:
        sums.append(sums[-1]+sums[-2]+fib[-1])
        fib.append(fib[-1]+fib[-2])
    ans = 0
    for f, total in reversed(list(zip(fib, sums))):
        if f <= n:
            n -= f
            ans += total
    return ans


if __name__ == "__main__":
    print(solve(23416728348467685))

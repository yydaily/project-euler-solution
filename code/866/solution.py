def solve(n):
    mod = 987654319
    expected = [1]
    for k in range(1, n+1):
        total = sum(a*b for a, b in zip(expected, reversed(expected)))
        expected.append((2*k-1)*total % mod)
    return expected[n]


if __name__ == "__main__":
    print(solve(100))

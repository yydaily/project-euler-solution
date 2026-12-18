def expected(n):
    s = str(n)
    # At the first match, exactly the matching prefixes survive as suffixes.
    total = 10**len(s) - len(s) + 1
    for j in range(1, len(s)):
        if s.endswith(s[:j]):
            total += 10**j
    return total


def solve(top, end):
    return sum(expected(top // i) for i in range(2, end))


if __name__ == "__main__":
    print(solve(10**16, 10**6))

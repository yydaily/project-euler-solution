def expected(n):
    s = str(n)
    # At the first match, exactly the matching prefixes survive as suffixes.
    total = 10**len(s) - len(s) + 1
    # A proper suffix can match only if it starts with the first digit.
    start = s.find(s[0], 1)
    while start != -1:
        if s.startswith(s[start:]):
            total += 10**(len(s) - start)
        start = s.find(s[0], start + 1)
    return total


def solve(top, end):
    return sum(expected(top // i) for i in range(2, end))


if __name__ == "__main__":
    print(solve(10**16, 10**6))

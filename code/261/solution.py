def solve(limit):
    pivots = set()
    base = 1
    while 2 * base * (base + 1) <= limit:
        # a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
        a = [0, base]
        while True:
            value = (4 * base + 2) * a[-1] - a[-2] + 2 * base
            if value > 3 * limit:
                break
            a.append(value)
            s = len(a) - 1
            for i in range(1, s // 2 + 1):
                k = (value + a[i] - a[s - i]) // 2
                if k <= limit:
                    pivots.add(k)
        base += 1
    return sum(pivots)


if __name__ == "__main__":
    print(solve(10**10))

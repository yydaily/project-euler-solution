from math import isqrt


def solve(limit):
    if limit < 1:
        return 0
    # Equal indices give exactly k = 2*m*(m+1).
    last = (isqrt(2 * limit + 1) - 1) // 2
    total = 2 * last * (last + 1) * (last + 2) // 3
    pivots = set()
    base = 1
    while base * (4 * base + 3)**2 <= 3 * limit:
        # a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
        a = [0, base, 4 * base * (base + 1)]
        while True:
            value = (4 * base + 2) * a[-1] - a[-2] + 2 * base
            if value > 3 * limit:
                break
            a.append(value)
            s = len(a) - 1
            for i in range(1, (s + 1) // 2):
                k = (value + a[i] - a[s - i]) // 2
                if k <= limit:
                    pivots.add(k)
        base += 1
    # Exclude pivots already counted by the equal-index formula.
    return total + sum(k for k in pivots if isqrt(2 * k + 1)**2 != 2 * k + 1)


if __name__ == "__main__":
    print(solve(10**10))

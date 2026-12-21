from math import gcd


def solve(digits):
    total = 0
    for d in range(1, (digits + 1) // 2 + 1):
        base = 10**d
        m = base - 1
        # Assign each entire prime power to x or x-1.
        for v in range(1, int(m**0.5) + 1):
            if m % v or gcd(v, m // v) != 1:
                continue
            for a in (v, m // v):
                b = m // a
                x = a * pow(a, -1, b) if b > 1 else m
                left, right = divmod(x*x, base)
                if left and right >= base // 10 and x*x < 10**digits:
                    total += x*x
    return total


if __name__ == "__main__":
    print(solve(16))

def steps(x, y):
    count = 0
    while y:
        count += x // y
        x, y = y, x % y
    return count


def subtotal(k):
    a, b = 6**k, 10**k
    total = 0
    for i in range(2*k + 1):
        for j in range(k + 1):
            d = 2**i * 3**j
            for _ in range(k + 1):
                if d*d > a*b:
                    break
                t = min(steps(a, d), steps(b, d))
                total += t
                if d > a:
                    total += t - 1
                d *= 5
    return total


def solve():
    return sum(subtotal(k) for k in range(1, 19))


if __name__ == "__main__":
    print(solve())

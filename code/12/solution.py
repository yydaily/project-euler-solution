from math import isqrt


def divisor_count(n):
    count = 0
    for d in range(1, isqrt(n) + 1):
        if n % d == 0:
            count += 1 if d * d == n else 2
    return count


if __name__ == "__main__":
    n = 1
    while True:
        a, b = n, n + 1
        if a % 2 == 0:
            a //= 2
        else:
            b //= 2

        # The two factors are coprime, so their divisor counts multiply.
        if divisor_count(a) * divisor_count(b) > 500:
            print(a * b)
            break
        n += 1

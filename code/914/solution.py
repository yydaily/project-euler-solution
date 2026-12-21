from math import gcd, isqrt


def largest(radius):
    limit = 2 * radius - 1
    center = max(1, isqrt((2*limit - isqrt(2*limit*limit)) // 4))
    best = 0
    for step in (-1, 1):
        n = center
        while n > 0 and 2*n*n < limit:
            m = isqrt(limit - n*n)
            if abs(n-center) > 2 and n*(m+1-n) <= best:
                break
            if (m+n) % 2 == 0:
                m -= 1
            while n*(m-n) > best:
                if gcd(m, n) == 1:
                    best = n*(m-n)
                    break
                m -= 2
            n += step
    return best


def solve():
    return largest(10**18)


if __name__ == "__main__":
    print(solve())

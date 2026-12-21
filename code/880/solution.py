from math import gcd, isqrt

MOD = 1031**3 + 2


def solve(n):
    bound = isqrt(isqrt(4*n)) + 1
    cubes = set()
    i = 1
    while i**3 <= 12*bound:
        cubes.add(i**3)
        i += 1

    total = 0
    for b in range(1, bound):
        div = 4 if b % 2 == 0 else 1
        for a in range(1, 2*b + bound):
            x = b * (b + 4*a)**3 // div
            if x > n:
                break
            y = 4*a * abs(a - 2*b)**3 // div
            if y == 0 or y > n or gcd(a, b) != 1:
                continue
            u, v = (b, 4*a) if div == 1 else (2*b, a)
            if u in cubes and v in cubes:
                continue
            t = isqrt(n // max(x, y))
            total += (x + y) * (t * (t + 1) * (2*t + 1) // 6)
    return total % MOD


if __name__ == "__main__":
    print(solve(1000000000000000))

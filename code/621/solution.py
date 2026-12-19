from math import sqrt

from numba import njit


@njit
def triples(n):
    # Count ordered positive odd triples via x <= y <= z.
    total = 0
    x = 1
    while 3*x*x <= n:
        remaining = n-x*x
        z = int(sqrt(remaining-x*x)) | 1
        for y in range(x, z+1, 2):
            target = remaining-y*y
            while z*z > target and z >= y:
                z -= 2
            if z < y:
                break
            if z*z == target:
                total += 1 if x == z else (3 if x == y or y == z else 6)
        x += 2
    return total


def solve(n):
    m = 8*n+3
    k = 0
    while m % 9 == 0:
        m //= 9
        k += 1
    count = triples(m)
    primitive = count * (3, 4, 2)[m % 3]
    for _ in range(k):
        count += primitive
        primitive *= 3
    return count


if __name__ == "__main__":
    print(solve(17526*10**9))

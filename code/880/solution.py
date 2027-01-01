from itertools import compress
from math import isqrt

MOD = 1031**3 + 2


def solve(n):
    bound = isqrt(isqrt(4*n)) + 1
    cubes = set()
    i = 1
    while i**3 <= 12*bound:
        cubes.add(i**3)
        i += 1

    prime = [0] * bound
    for p in range(2, bound):
        if not prime[p]:
            for i in range(p, bound, p):
                prime[i] = p

    total = 0
    for start, div in ((1, 1), (2, 4)):
        limit = 3*bound - 1
        for b in range(start, bound, 2):
            while limit and b * (b + 4*limit)**3 > div*n:
                limit -= 1
            if not limit:
                break
            last = min(limit, 2*b + bound - 1)
            # Mask the multiples of each distinct prime dividing b.
            valid = bytearray(b'\x01') * last
            d = b
            while d > 1:
                p = prime[d]
                valid[p-1::p] = bytes(last // p)
                while d % p == 0:
                    d //= p
            check_cube = (b if div == 1 else 2*b) in cubes
            for a in compress(range(1, last+1), valid):
                y = (4 // div) * a * abs(a - 2*b)**3
                if y == 0 or y > n:
                    continue
                if check_cube and (4 // div) * a in cubes:
                    continue
                x = b * (b + 4*a)**3 // div
                t = isqrt(n // max(x, y))
                total += (x + y) * (t * (t + 1) * (2*t + 1) // 6)
    return total % MOD


if __name__ == "__main__":
    print(solve(10**15))

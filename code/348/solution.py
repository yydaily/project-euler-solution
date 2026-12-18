from math import isqrt


def matches():
    mod = 16 * 9 * 7
    squares = {x*x % mod for x in range(mod)}
    buckets = [[] for _ in range(mod)]
    b = 2
    digits = 1
    while True:
        while b**3 < 10**digits:
            cube = b**3
            for r in squares:
                buckets[(cube + r) % mod].append(cube)
            b += 1
        start = 10**((digits - 1) // 2)
        for half in range(start, 10 * start):
            s = str(half)
            x = int(s + s[-1 - digits % 2::-1])
            ways = 0
            for cube in buckets[x % mod]:
                diff = x - cube
                if diff < 4:
                    break
                if isqrt(diff)**2 == diff:
                    ways += 1
                    if ways > 4:
                        break
            if ways == 4:
                yield x
        digits += 1


if __name__ == "__main__":
    from itertools import islice

    print(sum(islice(matches(), 5)))

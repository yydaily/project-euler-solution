from math import isqrt


def possible(a, b):
    if a <= 2:
        return True
    slack = 1 - a % 2
    blocks = (b + slack) // (a - 1)
    return b <= blocks * (a + 1) + slack


def enough_rooms(size, tau):
    # Every divisor a with a^3 <= 2*size gives a tileable room.
    spare = (tau + 1) // 2 - 200
    a = 1
    while a * a * a <= 2 * size:
        if size % a == 0:
            spare -= 1
            if spare < 0:
                return False
        a += 1
    return True


def solve(limit):
    primes = []
    for p in range(2, isqrt(limit) + 1):
        if all(p % q for q in range(2, isqrt(p) + 1)):
            primes.append(p)

    best = limit + 1

    def search(start, size, tau, factors):
        nonlocal best
        if tau >= 399 and enough_rooms(size, tau):
            sides = [1]
            for p, e in factors:
                base = sides[:]
                for j in range(1, e + 1):
                    power = p**j
                    sides.extend(a * power for a in base if (a * power)**2 <= size)
            if sum(not possible(a, size // a) for a in sides) == 200:
                best = min(size, best)
                return
        # Every additional prime factor can at most double tau.
        need = max(1, (398 // tau).bit_length())
        for i in range(start, len(primes)):
            p = primes[i]
            if size * p**need >= best:
                break
            value, e = size * p, 1
            while value < best:
                search(i + 1, value, tau * (e + 1), factors + [(p, e)])
                value *= p
                e += 1
            if start == 0:
                break  # Only even areas.

    search(0, 1, 1, [])
    return best


if __name__ == "__main__":
    print(solve(100_000_000))

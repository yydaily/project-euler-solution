from math import isqrt


def solve(limit):
    root = isqrt(limit - 1)
    factor = [0] * (root + 1)
    primes = []
    for p in range(2, root + 1):
        if not factor[p]:
            primes.append(p)
            for j in range(p, root + 1, p):
                factor[j] = p

    def search(value, ceiling, pending):
        # Only the largest pending prime can come next without a square.
        forced = max(pending, default=1)
        total = value if not pending and value > 1 else 0

        def take(p, exponent):
            x = value * p**exponent
            if x >= limit:
                return 0
            need = pending.copy()
            need.pop(p, None)
            t = p - 1
            while t > 1:
                q = factor[t]
                need[q] = (need.get(q, 0) + 1) % 3
                if need[q] == 0:
                    del need[q]
                t //= q
            subtotal = 0
            while x < limit:
                subtotal += search(x, p, need)
                x *= p**3
            return subtotal

        if forced > 1:
            total += take(forced, 3 if pending[forced] == 1 else 1)
        for p in primes:
            if p >= ceiling or value * p*p >= limit:
                break
            if p > forced:
                total += take(p, 2)
        return total

    return search(1, root + 1, {})


if __name__ == "__main__":
    print(solve(10**10))

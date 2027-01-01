PRIMES = (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53)


def minima(limit):
    best = {}

    def update(exponents, k, upper):
        # Factor k to obtain the minimum powers required by k | x.
        need = {}
        r = k
        for p in PRIMES:
            while r % p == 0:
                r //= p
                need[p] = need.get(p, 0) + 1
            if r == 1:
                break
        if len(need) <= len(exponents):
            for p in PRIMES:
                if len(need) == len(exponents):
                    break
                need.setdefault(p, 1)
            available = list(exponents)
            x = 1
            for p in sorted(need, reverse=True):
                i = len(available) - 1
                while i >= 0 and available[i] < need[p]:
                    i -= 1
                if i < 0:
                    break
                x *= p ** available.pop(i)
                if x > upper:
                    break
            else:
                best[k] = x

    def visit(exponents, bound, k):
        upper = best.get(k, limit + 1) - 1
        if bound <= upper:
            update(exponents, k, upper)

        # Children have different divisor counts, so keep the original limit.
        p = PRIMES[len(exponents)]
        for e in range(1, (exponents[-1] if exponents else 53) + 1):
            bound *= p
            if bound > limit:
                break
            visit(exponents + (e,), bound, k * (e + 1))

    visit((), 1, 1)
    return best


def solve(limit):
    return sum(minima(limit).values())


if __name__ == "__main__":
    print(solve(10000000000000000))

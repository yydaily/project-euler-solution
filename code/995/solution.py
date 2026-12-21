from math import gcd, isqrt, log10

LIMIT = 4000000


def solve(n):
    prime = bytearray(b"\1") * (LIMIT + 1)
    prime[:2] = b"\0\0"
    for i in range(2, isqrt(LIMIT) + 1):
        if prime[i]:
            prime[i*i::i] = bytes((LIMIT - i*i) // i + 1)

    total = 0.0
    for p in range(3, n, 2):
        if not prime[p]:
            continue
        size = p - 1
        div = [i for i in range(1, size+1) if size % i == 0]
        g = 2
        while any(pow(g, i, p) == 1 for i in div[:-1]):
            g += 1

        # Least prime of each multiplicative order, over all residue classes.
        least = dict.fromkeys(div, LIMIT + 1)
        r = 1
        for i in range(1, size):
            r = r * g % p
            order = size // gcd(i, size)
            q = r
            while q < least[order] and not prime[q]:
                q += p
            if q < least[order]:
                least[order] = q

        best = {1: 0.0}
        for h in div[:-1]:
            for order in div[1:]:
                step = order // gcd(order, h)
                if step == 1:
                    continue
                assert least[order] <= LIMIT
                cost = best[h] + (step-1) * log10(least[order])
                dest = h * step
                if dest not in best or cost < best[dest]:
                    best[dest] = cost
        total += best[size]
    exponent = int(total)
    return f"{10**(total-exponent):.5f}e{exponent}"


if __name__ == "__main__":
    print(solve(20000))

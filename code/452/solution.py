from math import comb, isqrt

MOD = 1_234_567_891


def solve(m, n):
    root = isqrt(m)
    small = [i-1 for i in range(root+1)]
    large = [0] + [m//i-1 for i in range(1, root+1)]
    primes = []
    # Count primes at all distinct quotients of m.
    for p in range(2, root+1):
        if small[p] == small[p-1]:
            continue
        before = len(primes)
        primes.append(p)
        for i in range(1, min(root, m//(p*p))+1):
            j = i*p
            large[i] -= (large[j] if j <= root else small[m//j]) - before
        for i in range(root, p*p-1, -1):
            small[i] -= small[i//p] - before

    weight = [comb(n+e-1, e) % MOD for e in range(m.bit_length())]

    def count(x, first):
        # Products > 1 without any of the first 'first' primes.
        pi = small[x] if x <= root else large[m//x]
        total = n * (pi - first)
        for j in range(first, len(primes)):
            p = primes[j]
            if p*p > x:
                break
            y, e = x//p, 1
            while y >= p:
                total += weight[e] * count(y, j+1) + weight[e+1]
                y //= p
                e += 1
        return total % MOD

    return (1 + count(m, 0)) % MOD


if __name__ == "__main__":
    print(solve(10**9, 10**9))

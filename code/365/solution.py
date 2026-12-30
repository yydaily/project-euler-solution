from math import comb, isqrt


def lucas(n, k, p):
    value = 1
    while k:
        n, a = divmod(n, p)
        k, b = divmod(k, p)
        if b > a:
            return 0
        value = value * comb(a, b) % p
    return value


def solve():
    primes = [p for p in range(1001, 5000, 2)
              if all(p % d for d in range(3, isqrt(p) + 1, 2))]
    residues = [lucas(10**18, 10**9, p) for p in primes]
    size = len(primes)
    inv = [[0]*size for _ in primes]
    digit = [[0]*size for _ in primes]
    for j, q in enumerate(primes):
        for i in range(j):
            inv[i][j] = pow(primes[i], -1, q)
            digit[i][j] = (residues[j] - residues[i]) * inv[i][j] % q

    # Two zero residues need only third primes with nonzero residues.
    nonzero = [i for i, value in enumerate(residues) if value]
    # x = residue[i] + p * (digit[i][j] + q * last).
    total = 0
    for i, p in enumerate(primes):
        row = digit[i]
        for j in range(i + 1, size - 1):
            a = row[j]
            inverses = inv[j]
            if not residues[i] and not residues[j]:
                last = sum(row[k] * inverses[k] % primes[k] for k in nonzero if k > j)
            else:
                last = sum((row[k] - a) * inverses[k] % primes[k]
                           for k in range(j + 1, size))
            total += (size - j - 1) * (residues[i] + p*a) + p * primes[j] * last
    return total


if __name__ == "__main__":
    print(solve())

from math import isqrt


def count(n):
    cutoff = min(1 << 20, isqrt(n))
    if cutoff == 0:
        return 0
    # Unvisited entries are 2. Replace mu(d) by M(d) after sieving its multiples.
    prefix = [2] * (cutoff + 1)
    prefix[0], prefix[1] = 0, 1
    primes = []
    total = n
    for d in range(2, cutoff + 1):
        mu = prefix[d]
        if mu == 2:
            primes.append(d)
            mu = -1
        for p in primes:
            k = p * d
            if k > cutoff:
                break
            if d % p == 0:
                prefix[k] = 0
                break
            prefix[k] = -mu
        if mu:
            total += mu * (n // (d * d))
        prefix[d] = prefix[d - 1] + mu

    # large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
    last = n // (cutoff + 1)**2
    large = [0] * (last + 1)
    for i in range(last, 0, -1):
        x = isqrt(n // i)
        r = isqrt(x)
        # Split d*j <= x at r and remove the overlap of the two strips.
        value = 1 - x + r * prefix[r]
        for j in range(2, r + 1):
            q = x // j
            subtotal = prefix[q] if q <= cutoff else large[i * j * j]
            value -= subtotal + q * (prefix[j] - prefix[j - 1])
        large[i] = value
        total += value - prefix[cutoff]
    return total


if __name__ == "__main__":
    print(count((1 << 50) - 1))

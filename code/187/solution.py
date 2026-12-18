from math import isqrt


def count(limit):
    root = isqrt(limit)
    # Keep the sieve counts only at small integers and quotients of limit.
    values = [limit // i for i in range(1, root + 1) if limit // i > root]
    values.extend(range(root, 0, -1))
    counts = {v: v - 1 for v in values}
    primes = []
    for p in range(2, root + 1):
        if counts[p] == counts[p - 1]:
            continue
        primes.append(p)
        before = counts[p - 1]
        for v in values:
            if v < p * p:
                break
            counts[v] -= counts[v // p] - before

    # Count p <= q with p*q <= limit.
    return sum(counts[limit // p] - counts[p - 1] for p in primes)


if __name__ == "__main__":
    print(count(10**8 - 1))

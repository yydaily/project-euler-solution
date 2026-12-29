from math import isqrt


def longest_prime_sum(limit):
    if limit <= 2:
        return 0

    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            composite[p * p :: p] = b"\x01" * len(range(p * p, limit, p))

    # The first k primes give the smallest possible sum of length k.
    primes = (p for p in range(2, limit) if not composite[p])
    prefix = [0]
    for p in primes:
        prefix.append(prefix[-1] + p)
        if prefix[-1] >= limit:
            break
    max_length = len(prefix) - 1
    if prefix[-1] >= limit:
        max_length -= 1

    for length in range(max_length, 0, -1):
        end = length
        while True:
            # Extend the shared prefix only when the window needs another prime.
            if end == len(prefix):
                p = next(primes, None)
                if p is None:
                    break
                prefix.append(prefix[-1] + p)
            total = prefix[end] - prefix[end - length]
            if total >= limit:
                break  # Moving a fixed-length window right only increases its sum.
            if not composite[total]:
                return total
            end += 1
    return 0


if __name__ == "__main__":
    print(longest_prime_sum(1_000_000))

from functools import lru_cache

PRIMES = (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
          43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97)


@lru_cache(maxsize=None)
def count(i, limit):
    if limit <= PRIMES[i]:
        return limit
    if i == 0:
        return limit.bit_length()  # Count 1, 2, 4, ... up to limit.
    # Split according to divisibility by the largest allowed prime.
    return count(i - 1, limit) + count(i, limit // PRIMES[i])


if __name__ == "__main__":
    print(count(len(PRIMES) - 1, 10**9))

from math import comb

PRIMES = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
          43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97]
WEIGHT = [(-1)**k * comb(k - 1, 3) if k >= 4 else 0 for k in range(26)]


def count(start, k, quotient):
    total = WEIGHT[k] * quotient
    for i in range(start, len(PRIMES)):
        if PRIMES[i] > quotient:
            break
        total += count(i + 1, k + 1, quotient // PRIMES[i])
    return total


if __name__ == "__main__":
    print(count(0, 0, 10**16 - 1))

from math import comb

PRIMES = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
          43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97]
WEIGHT = [(-1)**k * comb(k - 1, 3) if k >= 4 else 0 for k in range(26)]


# sums[i][q] counts multiples of the remaining primes when no pair fits.
def single_sums():
    sums = [None] * len(PRIMES)
    sums[-1] = [q // PRIMES[-1] for q in range(PRIMES[-1] ** 2)]
    for i in range(len(PRIMES) - 2, -1, -1):
        p = PRIMES[i]
        sums[i] = [q // p + sums[i + 1][q] for q in range(p * PRIMES[i + 1])]
    return sums


SINGLE = single_sums()


def count(start, k, quotient):
    total = WEIGHT[k] * quotient
    if start == len(PRIMES):
        return total
    if quotient < len(SINGLE[start]):
        return total + WEIGHT[k + 1] * SINGLE[start][quotient]
    for i in range(start, len(PRIMES)):
        if PRIMES[i] > quotient:
            break
        total += count(i + 1, k + 1, quotient // PRIMES[i])
    return total


if __name__ == "__main__":
    print(count(0, 0, 10**16 - 1))

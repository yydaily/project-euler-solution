from math import gcd

LIMIT = 10**18
SMALL = (3, 5, 7, 11, 13, 17, 19, 23)


def search(n, sigma, target, minimum):
    # The remaining coprime factor must have quotient target*n/(2*sigma).
    numerator = target * (n // 2)
    if numerator <= sigma:
        return n if numerator == sigma else 0
    den = sigma // gcd(numerator, sigma)
    if den > LIMIT // n or gcd(den, n) != 1:
        return 0

    if den > 1:
        p = 3
        while p * p <= den and den % p:
            p += 2
        candidates = (p if p * p <= den else den,)
    else:
        # An integer quotient >= 2 requires a prime below 29.
        candidates = SMALL

    total = 0
    for p in candidates:
        if p < minimum or n % p == 0:
            continue
        lower = p + 1 if den == 1 else minimum
        power = divisor_sum = 1
        while power <= LIMIT // n // p:
            power *= p
            divisor_sum += power
            total += search(n * power, sigma * divisor_sum, target, lower)
    return total


if __name__ == "__main__":
    print(sum(search(2**e, 2**(e + 1) - 1, t, 3)
              for t in range(3, 14, 2) for e in range(1, LIMIT.bit_length())))

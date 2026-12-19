import numpy as np
from numba import njit


@njit
def solve(n):
    root = int(n**0.5)
    one = np.zeros(root+1, np.int64)
    three = np.zeros_like(one)
    high1 = np.zeros_like(one)
    high3 = np.zeros_like(one)
    for i in range(1, root+1):
        one[i], three[i] = (i-1)//4, (i+1)//4
        high1[i], high3[i] = (n//i-1)//4, (n//i+1)//4

    # Sieve primes in the two odd residue classes.
    for p in range(3, root+1, 2):
        a, b = one[p-1], three[p-1]
        if one[p] == a and three[p] == b:
            continue
        flip = p % 4 == 3
        for i in range(1, min(root, n//(p*p))+1):
            j = i*p
            if j <= root:
                u, v = high1[j]-a, high3[j]-b
            else:
                u, v = one[n//j]-a, three[n//j]-b
            high1[i] -= v if flip else u
            high3[i] -= u if flip else v
        for i in range(root, p*p-1, -1):
            u, v = one[i//p]-a, three[i//p]-b
            one[i] -= v if flip else u
            three[i] -= u if flip else v

    parity = np.zeros(root+1, np.int8)
    total = 0
    for p in range(5, root+1, 4):
        if one[p] == one[p-1]:
            continue
        power = p
        while power <= root:
            for i in range(power, root+1, power):
                parity[i] ^= 1
            power *= p

        # Correct exponents 3,5,7,... of the unique odd-exponent prime.
        power, sign = p**3, -1
        while power <= n:
            for scale in (1, 2):
                total += sign*int((n//(scale*power))**0.5)
            sign = -sign
            if power > n//(p*p):
                break
            power *= p*p

    for scale in (1, 2):
        for m in range(1, int((n//scale)**0.5)+1):
            j = scale*m*m
            total += parity[m]
            total += high1[j] if j <= root else one[n//j]
    return total


if __name__ == "__main__":
    print(solve(10**12))

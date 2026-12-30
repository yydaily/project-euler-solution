from array import array
from math import isqrt


def primes(start, length):
    end = start + length
    composite = bytearray(length)
    for d in range(2, isqrt(end-1)+1):
        first = max(d*d, (start+d-1)//d*d)
        if first < end:
            composite[first-start::d] = b'\1' * ((end-1-first)//d+1)
    return (start+i for i, mark in enumerate(composite) if not mark)


MOD = 10**9 + 7


def solve(start, end):
    fact = array("I", [1]) * end
    for i in range(1, end):
        fact[i] = fact[i-1] * i % MOD

    # Accumulate each binomial as a fraction and invert the denominator only once.
    num, den = 0, 1
    for p in primes(start+1, end-start-1):
        num = (num+den) % MOD
        for j in range(1, isqrt(p)+1):
            # Number of unit steps possible after j long steps.
            i = p - 1 - isqrt(p*j*j - 1)
            divisor = fact[i] * fact[j] % MOD
            num = (num*divisor + den*fact[i+j]) % MOD
            den = den*divisor % MOD
    return num * pow(den, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10000000, 10010000))

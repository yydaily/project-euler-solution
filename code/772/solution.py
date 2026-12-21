from math import isqrt

MOD = 10**9 + 7


def solve(k):
    composite = bytearray((k+1)//2)
    for p in range(3, isqrt(k)+1, 2):
        if not composite[p//2]:
            composite[p*p//2::p] = bytes([1])*((k-p*p)//(2*p)+1)
    total = 2 << (k.bit_length()-1)
    for i in range(1, len(composite)):
        if not composite[i]:
            p = 2*i+1
            power = p
            while power*p <= k:
                power *= p
            total = total*power % MOD
    return total


if __name__ == "__main__":
    print(solve(10**8))

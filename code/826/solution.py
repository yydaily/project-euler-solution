from math import fsum, isqrt


def solve(limit):
    composite = bytearray(limit)
    for p in range(2, isqrt(limit-1)+1):
        if not composite[p]:
            composite[p*p::p] = bytes([1])*((limit-1-p*p)//p+1)
    primes = [p for p in range(3, limit, 2) if not composite[p]]
    return (7+8*fsum(1/(p+1) for p in primes)/len(primes))/18


if __name__ == "__main__":
    print(f"{solve(1000000):.10f}")

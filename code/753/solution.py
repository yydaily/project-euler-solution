from math import isqrt


def solve(limit):
    prime = bytearray(b"\x01") * limit
    prime[:2] = b"\0\0"
    for p in range(2, isqrt(limit - 1) + 1):
        if prime[p]:
            prime[p*p::p] = bytes((limit-1-p*p)//p + 1)

    total = sum((p-1)*(p-2) for p in range(2, limit) if prime[p])
    for b in range(1, isqrt(4*(limit-1)//27) + 1):
        t = 27*b*b
        for a in range(2 - b%2, isqrt(4*(limit-1)-t) + 1, 2):
            p = (a*a + t) // 4
            if a % 3 and prime[p]:
                trace = a if a % 3 == 1 else -a
                total += (trace-6)*(p-1)
    return total


if __name__ == "__main__":
    print(solve(6_000_000))

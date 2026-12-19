from array import array
from math import isqrt


def solve(limit):
    mod = 10**9 + 7
    prime = bytearray(b'\x01') * (limit + 1)
    for p in range(2, isqrt(limit) + 1):
        if prime[p]:
            prime[p*p::p] = bytes((limit - p*p) // p + 1)

    # Inverses are requested in increasing order for each of k and r.
    inv = array('I', [0, 1])
    k = r = 0
    count = boundary = total = 6
    for i in range(1, limit):
        if prime[i + 1]:
            k += 1
            if k == len(inv):
                inv.append(mod - mod // k * inv[mod % k] % mod)
            scaled = boundary * inv[k] % mod
            count = (6 * count + scaled * r) % mod
            boundary = scaled * i % mod
        else:
            r += 1
            if r == len(inv):
                inv.append(mod - mod // r * inv[mod % r] % mod)
            count = (6 * count - boundary) % mod
            boundary = boundary * (5 * i) % mod * inv[r] % mod
        total += count
    return total % mod


if __name__ == "__main__":
    print(solve(50_000_000))

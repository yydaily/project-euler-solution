from math import isqrt


def solve(limit):
    mod = 10**9 + 7
    prime = bytearray(b'\x01') * ((limit + 1) // 2)
    for p in range(3, isqrt(limit) + 1, 2):
        if prime[p // 2]:
            prime[p*p // 2::p] = bytes((limit - p*p) // (2*p) + 1)

    # Keep all three counts multiplied by scale = k! r!.
    k = r = 0
    count = boundary = total = 6
    scale = 1
    for i in range(1, limit):
        if i == 1 or (i % 2 == 0 and prime[i // 2]):
            k += 1
            factor = k
            count = (6 * count * k + boundary * r) % mod
            boundary = boundary * i % mod
        else:
            r += 1
            factor = r
            count = (6 * count - boundary) * r % mod
            boundary = boundary * (5 * i) % mod
        total = (total * factor + count) % mod
        scale = scale * factor % mod
    return total * pow(scale, mod - 2, mod) % mod


if __name__ == "__main__":
    print(solve(50_000_000))

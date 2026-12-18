from math import isqrt


def count(limit):
    last = (isqrt(2 * limit - 3) - 1) // 2
    bound = isqrt(limit - 1)
    # Index i represents the odd number 2*i + 1.
    odd = bytearray(b"\x01") * ((bound + 1) // 2)
    for p in range(3, isqrt(bound) + 1, 2):
        if odd[p // 2]:
            start = p * p // 2
            odd[start::p] = bytes((len(odd) - 1 - start) // p + 1)

    candidates = bytearray(b"\x01") * (last + 1)
    candidates[0] = 0
    for p in range(5, bound + 1, 4):
        if not odd[p // 2]:
            continue
        base = 2
        while True:
            root = pow(base, (p - 1) // 4, p)
            if root != 1 and root != p - 1:
                break
            base += 1
        # Solve 2*n + 1 = +/- root modulo p.
        first = (root - 1 + (p if root % 2 == 0 else 0)) // 2
        for start in (first, p - 1 - first):
            if 2 * start * (start + 1) + 1 == p:
                start += p
            if start <= last:
                candidates[start::p] = bytes((last - start) // p + 1)
    return candidates.count(1)


if __name__ == "__main__":
    print(count(5 * 10**15))

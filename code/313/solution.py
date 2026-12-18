from math import isqrt


def count(limit):
    composite = bytearray(limit)
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if not composite[p]:
            composite[p*p::2*p] = b"\x01" * ((limit - 1 - p*p) // (2*p) + 1)
    total = 2 if limit > 3 else 0  # 2 by 3 and 3 by 2
    for p in range(5, limit, 2):
        if not composite[p]:
            total += (p*p - 1) // 12
    return total


if __name__ == "__main__":
    print(count(10**6))

from array import array
from math import isqrt


def solve(limit, length):
    # Only the lower half can be used when computing another prime's weight.
    size = limit // 2
    split = (size + 1) // 2
    weight = array("H", [0]) * split
    composite = bytearray(size - split)
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if weight[p // 2]:
            continue
        start = p * p // 2
        if start < split:
            count = (split - 1 - start) // p + 1
            weight[start::p] = array("H", [p]) * count
            start += count * p
        if start < size:
            composite[start - split::p] = b'\x01' * ((size - 1 - start) // p + 1)

    total = 2 if limit > 2 and length == 2 else 0
    for i in range(1, split):
        p = weight[i]
        if p:
            weight[i] = weight[p // 2] + weight[i // p]
        else:
            # For n = 2*i+1, strip the powers of two from n-1.
            a = (i & -i).bit_length()
            weight[i] = a + weight[i >> a]
            if weight[i] + 2 == length:
                total += 2 * i + 1

    pos = composite.find(0)
    while pos >= 0:
        i = split + pos
        a = (i & -i).bit_length()
        if a + weight[i >> a] + 2 == length:
            total += 2 * i + 1
        pos = composite.find(0, pos + 1)
    return total


if __name__ == "__main__":
    print(solve(40_000_000, 25))

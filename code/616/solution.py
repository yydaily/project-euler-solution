from math import isqrt


def solve(limit):
    size = isqrt(limit)
    composite = bytearray(max(size, limit.bit_length()) + 1)
    for p in range(2, isqrt(len(composite)-1)+1):
        if not composite[p]:
            composite[p*p::p] = bytes([1]) * ((len(composite)-1-p*p)//p + 1)
    power = bytearray(size+1)
    total = 0
    for a in range(2, size+1):
        if power[a]:
            continue
        x, b = a*a, 2
        while x <= limit:
            if x <= size:
                power[x] = 1
            if x != 16 and (composite[a] or composite[b]):
                total += x
            x *= a
            b += 1
    return total


if __name__ == "__main__":
    print(solve(10**12))

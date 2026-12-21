def product(a, b):
    value = 0
    while a:
        if a & 1:
            value ^= b
        a >>= 1
        b <<= 1
    return value


def extensions(a, b, n):
    count = 0
    while True:
        a, b = b, a ^ (b << 1)
        if b > n:
            return count
        count += 1


def solve(n, m):
    side = 1
    while side * side <= m:
        side *= 2
    count = 0
    for b in range(min(side, n + 1)):
        for a in range(b + 1):
            k = product(a ^ b, a ^ b) ^ (product(a, b) << 1)
            if k > m:
                continue
            count += 1
            if b >= side // 2:
                count += extensions(a, b, n)
            if a >= side // 2 and a != b:
                count += extensions(b, a, n)
    return count


if __name__ == "__main__":
    print(solve(100000000000000000, 1000000))

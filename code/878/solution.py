def product(a, b):
    value = 0
    while a:
        if a & 1:
            value ^= b
        a >>= 1
        b <<= 1
    return value


def extensions(a, b, n):
    if not (a or b):
        return 0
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
    if m == 0:
        return 1
    levels = max(0, n.bit_length() - (side.bit_length()-1))
    first, second = [0]*side, [0]*side
    squares = [product(i, i) for i in range(side)]
    for i in range(side):
        x, y = 0, i
        for _ in range(levels):
            x, y = y, x ^ (y << 1)
        first[i], second[i] = x, y

    count = 0
    products = [0]*side
    for b in range(min(side, n+1)):
        for a in range(b+1):
            products[a] = (products[a >> 1] << 1) ^ (b if a & 1 else 0)
            if squares[a ^ b] ^ (products[a] << 1) > m:
                continue
            count += 1
            if levels and b >= side//2:
                count += levels-1 + ((first[a] ^ second[b]) <= n)
            if levels and a >= side//2 and a != b:
                count += levels-1 + ((first[b] ^ second[a]) <= n)
    return count


if __name__ == "__main__":
    print(solve(100000000000000000, 1000000))

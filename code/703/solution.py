from array import array

MOD = 1_001_001_011


def solve(n):
    size = 1 << n

    def successor(x):
        y = x >> (n-3)
        bit = (y >> 2) & ((y >> 1) ^ y)
        return ((x << 1) & (size-1)) | bit

    degree = bytearray(size)
    for x in range(size):
        top = x >> (n-2)
        degree[x] = 1 if top in (1, 2) else (0 if x & 1 else 2)

    off, on = array('I', [1])*size, array('I', [1])*size
    for x in range(size):
        while not degree[x]:
            degree[x] = 3  # processed, not a possible indegree
            y = successor(x)
            off[y] = off[y]*(off[x]+on[x]) % MOD
            on[y] = on[y]*off[x] % MOD
            degree[y] -= 1
            x = y

    result = 1
    for x in range(size):
        if degree[x] != 1:
            continue
        a, b, c, d = 1, 0, 0, 1
        while degree[x] == 1:
            degree[x] = 0
            a, b = (a+b)*off[x] % MOD, a*on[x] % MOD
            c, d = (c+d)*off[x] % MOD, c*on[x] % MOD
            x = successor(x)
        result = result*(a+d) % MOD
    return result


if __name__ == "__main__":
    print(solve(20))

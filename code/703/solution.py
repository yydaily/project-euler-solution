MOD = 1_001_001_011


def solve(n):
    size = 1 << n
    edges = [0]*size
    degree = bytearray(size)
    for x in range(size):
        y = x >> (n-3)
        bit = (y >> 2) & ((y >> 1) ^ y)
        dest = ((x << 1) & (size-1)) | bit
        edges[x] = dest
        degree[dest] += 1

    off, on = [1]*size, [1]*size
    queue = [i for i, d in enumerate(degree) if not d]
    for x in queue:
        y = edges[x]
        off[y] = off[y]*(off[x]+on[x]) % MOD
        on[y] = on[y]*off[x] % MOD
        degree[y] -= 1
        if not degree[y]:
            queue.append(y)

    result = 1
    for x in range(size):
        if not degree[x]:
            continue
        a, b, c, d = 1, 0, 0, 1
        while degree[x]:
            degree[x] = 0
            a, b = (a+b)*off[x] % MOD, a*on[x] % MOD
            c, d = (c+d)*off[x] % MOD, c*on[x] % MOD
            x = edges[x]
        result = result*(a+d) % MOD
    return result


if __name__ == "__main__":
    print(solve(20))

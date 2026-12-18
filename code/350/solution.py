def solve(g, limit, n):
    mod = 101**4
    bound = limit // g
    powers = [pow(i, n, mod) for i in range(bound.bit_length() + 1)]
    weight = [0] + [(powers[e + 1] - 2 * powers[e] + powers[e - 1]) % mod
                    for e in range(1, bound.bit_length())]

    factor = [0] * (bound + 1)
    ways = [1] * (bound + 1)
    total = limit - g + 1
    for k in range(2, bound + 1):
        if not factor[k]:
            for j in range(k, bound + 1, k):
                factor[j] = k
        p = factor[k]
        rest, e = k // p, 1
        while rest % p == 0:
            rest //= p
            e += 1
        ways[k] = ways[rest] * weight[e] % mod
        total += ways[k] * (limit // k - g + 1)
    return total % mod


if __name__ == "__main__":
    print(solve(10**6, 10**12, 10**18))

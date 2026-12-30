from array import array


def solve(g, limit, n):
    mod = 101**4
    bound = limit // g
    powers = [pow(i, n, mod) for i in range(bound.bit_length() + 1)]
    weight = [0] + [(powers[e + 1] - 2 * powers[e] + powers[e - 1]) % mod
                    for e in range(1, bound.bit_length())]

    # Earlier entries hold weights, later entries hold a prime divisor or zero.
    table = array("I", [0]) * (bound + 1)
    if bound:
        table[1] = 1
    total = limit - g + 1
    for k in range(2, bound + 1):
        p = table[k]
        if not p:
            p = k
            if p * p <= bound:
                for j in range(p * p, bound + 1, p):
                    table[j] = p
        rest, e = k // p, 1
        while rest % p == 0:
            rest //= p
            e += 1
        table[k] = table[rest] * weight[e] % mod
        total += table[k] * (limit // k - g + 1)
    return total % mod


if __name__ == "__main__":
    print(solve(10**6, 10**12, 10**18))

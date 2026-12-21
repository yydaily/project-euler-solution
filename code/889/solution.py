from math import comb

MOD = 1000062031


def solve(k, t, r):
    number = total = higher = 0
    for j in range(r, -1, -1):
        coefficient = comb(r, j)
        for b in range(coefficient.bit_length() - 1, -1, -1):
            if coefficient >> b & 1:
                i = j*t + b
                bit = pow(2, i, MOD)
                number += bit
                total += (k - i - 2*higher) * bit
                higher += 1
    correction = 2*higher - k - 2
    return ((pow(2, k, MOD) + 1) * total + number * correction) % MOD


if __name__ == "__main__":
    print(solve(10**18 + 31, 10**14 + 31, 62))

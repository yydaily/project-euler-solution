from math import isqrt

MOD = 999999001


def solve(n, m):
    sums = [1] + [0]*(m-1)
    for p in range(2, n+1):
        if any(p % j == 0 for j in range(2, isqrt(p)+1)):
            continue

        length, q = 1, p
        while q <= n:
            length += sum((n-j+1)*(n-j+2)//2 for j in range(q, n+1, q))
            q *= p

        shift, weight = 0, 1
        current = [0]*m
        for bit in bin(length)[2:]:
            current = [(v + weight*current[i-shift]) % MOD
                       for i, v in enumerate(current)]
            shift, weight = 2*shift % m, weight*weight % MOD
            if bit == "1":
                current = [(v + weight*sums[i-shift]) % MOD
                           for i, v in enumerate(current)]
                shift, weight = (shift+1) % m, weight*p % MOD
        sums = current
    return sums[0]


if __name__ == "__main__":
    print(solve(1000, 1000))

MOD = 10**9 + 7


def solve(n):
    all_ways = pow(2, n-1, MOD)
    total = 0
    for bit in range(n.bit_length()):
        b = 1 << bit
        f = [1]
        for i in range(1, n+1):
            value = 2*f[i-1] - (i == 1) + (i == b) - (i == b+1)
            if i >= b:
                value -= 3*f[i-b]
            if i > b:
                value += 2*f[i-b-1]
            f.append(value % MOD)
        odd = (all_ways - f[n])*500000004 % MOD
        total += b*odd
    return (total - n%2) % MOD


if __name__ == "__main__":
    print(solve(10000))

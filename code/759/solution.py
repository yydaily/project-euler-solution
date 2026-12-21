MOD = 1_000_000_007


def solve(n):
    # m[i][j] sums x**i * popcount(x)**j for 0 <= x < prefix.
    m = [[0] * 3 for _ in range(3)]
    prefix = ones = 0
    for bit in bin(n+1)[2:]:
        nxt = [[0] * 3 for _ in range(3)]
        for i in range(3):
            even = [(1 << i) * v for v in m[i]]
            odd = even.copy()
            for j in range(3):
                if i == 1:
                    odd[j] += m[0][j]
                elif i == 2:
                    odd[j] += 4*m[1][j] + m[0][j]
            nxt[i][0] = (even[0] + odd[0]) % MOD
            nxt[i][1] = (even[1] + odd[1] + odd[0]) % MOD
            nxt[i][2] = (even[2] + odd[2] + 2*odd[1] + odd[0]) % MOD

        prefix = 2*prefix % MOD
        if bit == "1":
            power = 1
            for i in range(3):
                term = power
                for j in range(3):
                    nxt[i][j] = (nxt[i][j] + term) % MOD
                    term = term * ones % MOD
                power = power * prefix % MOD
            prefix += 1
            ones += 1
        m = nxt
    return m[2][2]


if __name__ == "__main__":
    print(solve(10**16))

MOD = 987654321


def solve(n):
    survivor = total = 1
    for i in range(n.bit_length()-2, -1, -1):
        m = (n >> (i+1)) % MOD
        survivor = 2*(m+1-survivor) % MOD
        total = (1 + 2*m*(m+3) - 4*total) % MOD
        if not (n >> i) & 1:
            total = (total-survivor) % MOD
    return total


if __name__ == "__main__":
    print(solve(10**18))

from numba import njit

MOD = 1_000_000_007


@njit
def solve(m):
    total = (m*(m-1) % MOD * (m-2) % MOD * 166666668) % MOD
    total += 3*(m-1)*(m-2)
    i = 1
    while 4*i*i <= m:
        for j in range(i, m // (4*i) + 1):
            square = 4*i*(i+1)*j*(j+1)
            root = int(square**0.5)
            if root*root > square:
                root -= 1
            left = m - (2*i*j + i + j + 1) - root
            if left < 0:
                break
            ways = 2*left + int(root*root == square)
            total += (3 if i == j else 6) * ways
        i += 1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**8))

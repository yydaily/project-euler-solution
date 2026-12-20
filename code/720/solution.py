from numba import njit

MOD = 1_000_000_007


@njit
def interior(n, a, b, left, rank):
    # A local value x with Lehmer digit d contributes d + a*x + b.
    if n > 4:
        rank = interior(n // 2, 2 * a + 1, b, left, rank)
        left -= n // 2 - 2
        rank = (rank * left + a + b) % MOD
        rank = (rank * (left - 1) + n // 2 - 2 + a * (n - 2) + b) % MOD
        return interior(n // 2, 2 * a, a + b, left - 2, rank)
    rank = (rank * left + 1 + 2 * a + b) % MOD
    return (rank * (left - 1) + a + b) % MOD


def solve(n):
    # The first and last digits are zero, with final multiplier 1.
    return (1 + interior(n, 0, 0, n - 1, 0)) % MOD


if __name__ == "__main__":
    print(solve(2**25))

MOD = 10**9


def solve(a, b, c):
    # F(n) = n + 4*(a-c) + (4*a-3*c)*floor((b-n)/a).
    q, r = divmod(b, a)
    floors = a * q * (q - 1) // 2 + q * (r + 1)
    return (b * (b + 1) // 2 + 4 * (a - c) * (b + 1) + (4*a - 3*c) * floors) % MOD


if __name__ == "__main__":
    print(f"{solve(21**7, 7**21, 12**7):09d}")

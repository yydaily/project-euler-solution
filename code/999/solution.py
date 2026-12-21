from functools import lru_cache

MOD = 1234567891


@lru_cache(None)
def solve(n):
    if n <= 4:
        return (0, 1, 1, 1, 2)[n]
    k = n // 2
    a, b, c, d, e = (solve(i) for i in range(k-2, k+3))
    if n % 2:
        left, right = e * c**3, b * d**3
        value = left - 2*right if k % 2 else right - 2*left
    else:
        value = c * (e*b*b - a*d*d)
        if k % 2:
            value = -value
    return value % MOD


if __name__ == "__main__":
    print(solve(1000000000000000003))

MOD = 10**9+7


def prefix(k):
    q, r = divmod(k, 9)
    return ((6+r*(r+3)//2)*pow(10, q, MOD)-k-6) % MOD


def solve():
    a, b = 0, 1
    ans = 0
    for _ in range(2, 91):
        a, b = b, a+b
        ans += prefix(b)
    return ans % MOD


if __name__ == "__main__":
    print(solve())

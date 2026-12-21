MOD = 1_000_000_007


def triangle(x):
    return x * (x+1) // 2


def solve(n):
    pairs = triangle(n+1)
    result = 0
    bit = 1
    while bit <= n:
        q, r = divmod(n, 2*bit)
        partial = triangle(r+1) - 2*triangle(max(0, r+1-bit))
        zero = triangle(q)*bit*bit + (q+1)*partial
        result += 2*bit*(pairs-zero)
        bit *= 2
    return result % MOD


if __name__ == "__main__":
    print(solve(10**18))

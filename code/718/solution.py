MOD = 1_000_000_007


def solve(p):
    a, b, c = 17**p, 19**p, 23**p
    step = b * pow(c, -1, a) % a
    offset = a + b + c
    k = best = twice = 0
    for _ in range(a):
        best = min(best, c * k)
        first = offset + best
        count, residue = divmod(first, a)
        twice += count * (first - a + residue)
        k = (k + step) % a
        best += b
    return twice // 2 % MOD


if __name__ == "__main__":
    print(solve(6))

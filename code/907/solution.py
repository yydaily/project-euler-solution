MOD = 10**9 + 7
RULE = [-1, 1, -3, 4, -4, 5, -3, 2]


def multiply(a, b):
    t = [0] * 15
    for i, u in enumerate(a):
        for j, v in enumerate(b):
            t[i+j] += u*v
    for k in range(14, 7, -1):
        for j, v in enumerate(RULE):
            t[k-8+j] += v*t[k]
    return [v % MOD for v in t[:8]]


def solve(n):
    start = [2, 6, 12, 16, 22, 36, 58, 82]
    acc, x = [1], [0, 1]
    e = n - 2
    # One cup has two orientations, the same count as two cups.
    while e > 0:
        if e % 2:
            acc = multiply(acc, x)
        x = multiply(x, x)
        e //= 2
    return sum(c*v for c, v in zip(acc, start)) % MOD


if __name__ == "__main__":
    print(solve(10000000))

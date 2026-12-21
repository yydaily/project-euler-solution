MOD = 1123581313


def multiply(x, y):
    a, b = x
    c, d = y
    return (a*c + b*d) % MOD, (a*d + b*c + 3*b*d) % MOD


def powers(base, k):
    prev = curr = base
    a = b = 0
    for _ in range(2, k+1):
        a, b = (a+curr[0]) % MOD, (b+curr[1]) % MOD
        prev, curr = curr, multiply(prev, curr)
    return a, b


def solve(k):
    return multiply(powers((0, 1), k), powers((-1, 1), k))[1]


if __name__ == "__main__":
    print(solve(50))

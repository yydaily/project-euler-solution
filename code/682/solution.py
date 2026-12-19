MOD = 10**9+7


def multiply(a, b):
    out = [0]*(len(a)+len(b)-1)
    for i, x in enumerate(a):
        for j, y in enumerate(b):
            out[i+j] = (out[i+j]+x*y) % MOD
    return out


def factor(d):
    return [1]+[0]*(d-1)+[-1]


def coefficient(p, q, n):
    while n:
        neg = [x if i % 2 == 0 else -x for i, x in enumerate(q)]
        p = multiply(p, neg)[n % 2::2]
        q = multiply(q, neg)[::2]
        n //= 2
    return p[0]  # q[0] stays 1


def solve(n):
    terms = [(0, 0, 2, 1), (1, 1, 3, -1), (3, 5, 1, 1)]
    base = [1]
    for d in (1, 2, 3):
        base = multiply(base, factor(d))
    base = multiply(base, base)
    ans = 0
    for a, i, u, sign in terms:
        for b, j, v, other in terms:
            if n >= i+j:
                p = multiply(factor(u), factor(v))
                q = multiply(base, factor(4+a+b))
                ans += sign*other*coefficient(p, q, n-i-j)
    return ans % MOD


if __name__ == "__main__":
    print(solve(10**7))

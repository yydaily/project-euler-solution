MOD = 10**9+7


def solve(n):
    # Nonconstant terms of Euler's product Q with reversed signs.
    terms = []
    k = 1
    while k*(3*k-1)//2 <= n:
        d = k*(3*k-1)//2
        sign = 1 if k % 2 else -1
        terms.extend(((d, sign), (d+k, sign)))
        k += 1

    a = [0]*(n+1)
    half = [0]*(n+1)
    middle = [0]*(n+1)
    divisor = [0]*(n+1)
    forest = [1]+[0]*n
    prefix = 0
    for i in range(1, n+1):
        # Q*A=x, Q*H=x+x*H-x*Q/(1-x), Q*middle=x*H(x^2).
        ai = int(i == 1)
        hi = ai + half[i-1] - 1
        mi = half[i//2] if i % 2 else 0
        for d, sign in terms:
            if d >= i:
                break
            ai += sign*a[i-d]
            hi += sign*(1+half[i-d])
            mi += sign*middle[i-d]
        a[i], half[i], middle[i] = ai % MOD, hi % MOD, mi % MOD
        end = a[i]-1
        oriented = (half[i]-end-prefix) % MOD
        prefix = (prefix+half[i]) % MOD
        fixed = middle[i] + (half[i//2] if i % 2 == 0 else 0)
        small = 1+max(0, (i-2)//2)
        center = end-max(0, i-2)
        trees = (small+center+(oriented+fixed)*500000004) % MOD
        for j in range(i, n+1, i):
            divisor[j] = (divisor[j]+i*trees) % MOD
        forest[i] = sum(divisor[j]*forest[i-j] for j in range(1, i+1)) % MOD
        forest[i] = forest[i]*pow(i, -1, MOD) % MOD
    return forest[n]


if __name__ == "__main__":
    print(solve(2019))

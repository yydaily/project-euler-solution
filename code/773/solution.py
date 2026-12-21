from math import isqrt

MOD = 10**9 + 7


def solve(k):
    product = phi = 1
    weight = [1, 0, 0, 0]
    p = 7
    for _ in range(k):
        while any(p % d == 0 for d in range(3, isqrt(p)+1, 2)):
            p += 10
        product = product*p % MOD
        phi = phi*(p-1) % MOD
        weight = [(weight[i]-weight[i-1]) % MOD for i in range(4)]
        p += 10
    correction = sum(w*r for w, r in zip(weight, (2, -4, -2, 4)))
    return product * (5*phi + correction) % MOD


if __name__ == "__main__":
    print(solve(97))

from math import gcd, isqrt


def solve(n):
    total = 0
    bound = isqrt(n-1)
    for p in range(1, isqrt(4*n-1)+1):
        for q in range(p//4+1, min(bound, (n//p+p)//5)+1):
            s = p*(5*q-p)
            if s-p*q < q*q < s and gcd(p, q) == 1:
                k = n//s
                total += s*k*(k+1)//2
    return total


if __name__ == "__main__":
    print(solve(10000000))

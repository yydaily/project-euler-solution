from math import gcd, isqrt


def solve(n):
    total = 0
    for y in range(1, isqrt(isqrt(n))+1):
        for x in range(1, y+1):
            b = (y*(x+y))**2
            if b > n:
                break
            if gcd(x, y) != 1:
                continue
            a, c, k = (x*(x+y))**2, (x*y)**2, n//b
            total += (a+b+c)*k*(k+1)//2
    return total


if __name__ == "__main__":
    print(solve(10**9))

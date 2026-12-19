from math import sqrt


def expected(a, b, p):
    x, y = (1-p)*a, (1-p)*b
    d = sqrt(p*p+2*p*(x+y)+(x-y)**2)
    return 2*a/(d*(p+(y-x)+d))


def solve(n):
    total = 0.0
    for k in range(3, n+1):
        a = 1/sqrt(k+3)
        total += expected(a, a+1/k**2, 1/k**3)
    return total


if __name__ == "__main__":
    print(f"{solve(50):.4f}")

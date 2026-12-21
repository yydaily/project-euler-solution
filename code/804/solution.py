from math import isqrt


def solve(n):
    total = 2*isqrt(n)
    for y in range(1, isqrt(4*n//163)+1):
        r = isqrt(4*n-163*y*y)
        total += 2*(r+1-(r+y)%2)
    return total


if __name__ == "__main__":
    print(solve(10000000000000000))

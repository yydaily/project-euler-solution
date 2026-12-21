from math import gcd

from numba import njit


@njit
def solve(n):
    total = 0
    for step in (1, 19):
        b = 1
        while 81*b*b <= 4*step*n:
            a = (9*b//step+1)*step
            while True:
                z = 5*a*a - 34*a*b + 57*b*b
                if z > 4*step*n:
                    break
                scale = step * (4 if a % 2 and b % 2 else 1)
                if (step == 19 or a % 19 != 0) and z <= scale*n:
                    x = 4*a*b
                    y = 3*a*a - 34*a*b + 95*b*b
                    if x <= y and gcd(a, b) == 1:
                        total += (x+y+z)//scale
                a += step
            b += 1
    return total


if __name__ == "__main__":
    print(solve(10**9))

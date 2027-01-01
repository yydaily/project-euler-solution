from math import sqrt

from numba import njit


@njit
def solve(n):
    total = 0
    for step in (1, 19):
        bound = 4*step*n
        blocked = [0]*(int(sqrt(bound))//step+1)
        b = 1
        while 156*b*b < bound:
            if step == 19 and b % 19 == 0:
                b += 1
                continue
            first = 9*b//step+1
            last = (17*b+int(sqrt(5*bound+4*b*b)))//(5*step)
            # a = step*k. Mark only the k sharing a prime with this b.
            w, p = b, 2
            while w > 1:
                if p*p > w:
                    p = w
                if w % p == 0:
                    for k in range((first+p-1)//p*p, last+1, p):
                        blocked[k] = b
                    while w % p == 0:
                        w //= p
                p += 1
            for k in range(first, last+1):
                if blocked[k] == b or (step == 1 and k % 19 == 0):
                    continue
                a = step*k
                scale = step * (4 if a % 2 and b % 2 else 1)
                z = 5*a*a - 34*a*b + 57*b*b
                if z <= scale*n:
                    x = 4*a*b
                    y = 3*a*a - 34*a*b + 95*b*b
                    if x <= y:
                        total += (x+y+z)//scale
            b += 1
    return total


if __name__ == "__main__":
    print(solve(10**9))

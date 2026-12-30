from math import gcd, sqrt
import numpy as np
from numba import njit


@njit
def tail(x, y, r, s, limit):
    # z = g*r*u^2, w = g*s*v^2, gcd(r*u^2, s*v^2) = 1.
    # Since g and v are positive, s <= b < a+x+y and u <= limit.
    if s >= r*limit*limit+x+y:
        return 0
    total = 0
    u = 1
    while r*u**4 <= s*limit*limit:
        a = r*u*u
        v = int(sqrt(a//s))
        if s*v*v < a:
            v += 1
        while u*v <= limit and s*v*v < min(3*a, a+x+y):
            b = s*v*v
            lo = (y+a-1)//a
            hi = limit//(u*v)
            if b > a:
                hi = min(hi, (x+y-1)//(b-a))
            step = 1
            if (a+b) % 2:
                lo += (x+y-lo) % 2
                step = 2
            elif (x+y) % 2:
                hi = 0
            if lo <= hi and gcd(a, b) == 1:
                count = (hi-lo)//step+1
                sum_g = count*(2*lo+(count-1)*step)//2
                total += count*(x+y)+(a+b)*sum_g
            v += 1
        u += 1
    return total


@njit
def solve(n):
    root = np.ones(n+1, np.int16)
    for i in range(2, int(sqrt(n))+1):
        root[i*i::i*i] = i
    # Store one prime factor per integer.
    head = np.zeros(n+1, np.int32)
    for i in range(2, n+1):
        if not head[i]:
            for j in range(i, n+1, i):
                head[j] = i
    divs = np.empty(256, np.int64)
    divs[0] = 1
    result = 0
    x = 1
    while x*x <= n:
        y = x
        while x*y**3 <= n*n:
            m = root[x*y]
            h = x*y//(m*m)
            limit = n//(h*m)
            length = 1
            q = h
            while q > 1:
                p = head[q]
                q //= p
                for i in range(length):
                    divs[length+i] = divs[i]*p
                length *= 2
            for i in range(length):
                r = divs[i]
                result += tail(x, y, r, h//r, limit)
            y += 1
        x += 1
    return result


if __name__ == "__main__":
    print(solve(10**6))

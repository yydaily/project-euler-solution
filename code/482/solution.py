import numpy as np
from math import gcd, sqrt
from numba import njit


@njit
def solve(perimeter):
    s = perimeter//2
    limit = int(s/sqrt(27))
    # Two passes build contiguous lists of long legs for each short leg r.
    offsets = np.zeros(limit+2, dtype=np.int64)
    legs = np.empty(0, dtype=np.int64)
    for phase in range(2):
        # Minimize the semiperimeter by making the other tangents equal.
        for m in range(2, int(sqrt(s))+1):
            for n in range(1+(m % 2), m, 2):
                h = m*m+n*n
                if h >= s:
                    break
                a, b = m*m-n*n, 2*m*n
                r, x = min(a, b), max(a, b)
                if r > limit:
                    continue
                copies = s*x//(x*x+2*r*(r+h))
                if not copies or gcd(m, n) != 1:
                    continue
                for k in range(1, min(limit//r, copies)+1):
                    if phase == 0:
                        offsets[k*r] += 1
                    else:
                        offsets[k*r] -= 1
                        legs[offsets[k*r]] = k*x
        if phase == 0:
            for i in range(1, limit+2):
                offsets[i] += offsets[i-1]
            legs = np.empty(offsets[-1], dtype=np.int64)

    total = 0
    for r in range(1, limit+1):
        rr = r*r
        for i in range(offsets[r], offsets[r+1]):
            for j in range(offsets[r], i+1):
                x, y = legs[i], legs[j]
                if x+y >= s:
                    continue
                num, den = rr*(x+y), x*y-rr
                if num % den:
                    continue
                z = num//den
                if z <= min(x, y) and x+y+z <= s:
                    total += 2*(x+y+z)
                    for t in (x, y, z):
                        total += int(sqrt(t*t+rr))
    return total


if __name__ == "__main__":
    print(solve(10**7))

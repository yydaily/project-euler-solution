import numpy as np
from numba import njit


@njit
def gcd(a, b):
    while b:
        a, b = b, a % b
    return a


@njit
def solve(n):
    divisors = [np.empty(0, dtype=np.int64)]
    for i in range(1, n+1):
        small = [d for d in range(1, i+1) if i*i % d == 0]
        divisors.append(np.array(small + [i*i//d for d in small[:-1][::-1]]))

    total = 0
    for a in range(2, n):
        aa = a*a
        for b in range(1, a*(n-a)//(n+a)+1):
            w = a*(a+b)
            hi = aa-b*b
            lo = (w*w-1)//(n*b+w)+1
            right = divisors[a+b]
            left = end = len(right)
            for u in divisors[a]:
                if u > hi:
                    break
                while end > 0 and u*right[end-1] > hi:
                    end -= 1
                while left > 0 and u*right[left-1] >= lo:
                    left -= 1
                for i in range(left, end):
                    v = right[i]
                    d = u*v
                    if (aa-d) % b or gcd(v, aa//u) != 1:
                        continue
                    value = w*w//d-w
                    if value % b == 0:
                        total += value//b
    return total


if __name__ == "__main__":
    print(solve(10000))

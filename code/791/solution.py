from math import sqrt

from numba import njit


@njit
def squares(k):
    return k*(k+1)*(2*k+1)//6


@njit
def solve(n):
    ans = 6 if n >= 3 else 0
    for u in range(int(sqrt(n))+1):
        low = max(2, u)
        limit = 2*n - u*(u+1)
        high = (int(sqrt(4*limit+1))-1)//2
        below = squares(low-1)
        for v in range(u+1):
            room = limit - v*(v+1)
            while high*(high+1) > room:
                high -= 1
            if high < low:
                break
            count = high-low+1
            part = squares(high) - below + count*(u*u+v*v)
            # The partner -v-1 has the same upper bound and a larger square.
            if v < u:
                part += part + count*(2*v+1)
            ans += 2*part
        ans %= 433494437
    return ans


if __name__ == "__main__":
    print(solve(100000000))

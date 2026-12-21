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
        for v in range(-u, u+1):
            room = 2*n - u*(u+1) - v*(v+1)
            if room < low*(low+1):
                continue
            high = (int(sqrt(4*room+1))-1)//2
            part = squares(high)-squares(low-1) + (high-low+1)*(u*u+v*v)
            ans = (ans+2*part) % 433494437
    return ans


if __name__ == "__main__":
    print(solve(100000000))

from numba import njit

MOD = 10**9+7


@njit
def solve(n):
    ans = 0
    k = 1
    while k*(k+1)//2 <= n:
        count = n-k*(k+1)//2+1
        q, r = count//k % MOD, count % k
        triangle = q*(q+1)//2 % MOD
        ans = (ans+k*triangle+r*(q+1)) % MOD
        k += 1
    return ans


if __name__ == "__main__":
    print(solve(10**16))

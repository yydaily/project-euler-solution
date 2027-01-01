from math import isqrt

MOD = 1020340567


def solve(n):
    r = isqrt(n)
    size = r + n//(r+1)
    sums = [0]*(size+1)
    # Visit the distinct floor quotients of n in increasing order.
    for i in range(1, size+1):
        t = i if i <= r else n//(size+1-i)
        total = pow(2, t, MOD)
        left = 2
        while left <= t:
            q = t//left
            right = t//q
            index = q if q <= r else size+1-n//q
            total -= (right-left+1)*sums[index]
            left = right+1
        sums[i] = total % MOD
    return sums[size]


if __name__ == "__main__":
    print(solve(10000000))

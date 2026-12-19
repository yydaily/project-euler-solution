from math import gcd

MOD = 10**9


def root(n, k):
    lo, hi = 1, n+1
    while hi-lo > 1:
        mid = (lo+hi)//2
        if mid**k <= n:
            lo = mid
        else:
            hi = mid
    return lo


def solve(n):
    m = n.bit_length()-1
    count = [0]*(m+1)
    for i in range(m, 0, -1):
        count[i] = root(n, i)-1-sum(count[2*i::i])
    total = 0
    for i in range(1, m+1):
        for j in range(1, m+1):
            if gcd(i, j) == 1:
                total += count[i]*count[j]-count[max(i, j)]+1
    return total % MOD


if __name__ == "__main__":
    print(f"{solve(10**18):09d}")

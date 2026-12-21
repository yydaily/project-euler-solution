from math import comb

MOD = 1_000_000_007


def failures(capacity, n):
    half = capacity//2
    if n <= half or capacity <= 2:
        return 0
    extra = n-half
    m = max(0, extra-half//2)
    center = m*(m-1)*(4*m+1)//6
    return 3*failures(half, extra)+center


def solve(n):
    total = 0
    half = 1
    k = 1
    while half < n:
        end = min(2*half, n)
        count = comb(end+3, 3)-comb(half+3, 3)
        total += k*count+failures(2*half, end)
        half *= 2
        k += 1
    return total % MOD


if __name__ == "__main__":
    print(solve(1111111111111111111))

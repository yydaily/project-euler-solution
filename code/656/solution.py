from math import isqrt

MOD = 10**15


def first_sum(n, count):
    root = isqrt(n)
    m, d, a = 0, 1, root
    previous, current = 0, 1
    total = 0
    upper = True
    while count:
        m = d*a-m
        d = (n-m*m)//d
        a = (root+m)//d
        if upper:
            k = min(count, a)
            total += k*previous+k*(k+1)//2*current
            count -= k
        previous, current = current, (previous+a*current) % MOD
        upper = not upper
    return total % MOD


if __name__ == "__main__":
    print(f"{sum(first_sum(n, 100) for n in range(2, 1001) if isqrt(n)**2 != n) % MOD:015d}")

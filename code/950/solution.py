from math import isqrt

MOD = 10**9


def treasure(n, coins, d):
    first = min(n, 2*coins+2)
    pairs = first//2
    total = coins*first - pairs*(pairs-1) - (first%2)*pairs
    s, keep = first, 0
    while s <= n:
        gap = max(1, s-2*coins)
        while True:
            price = isqrt(gap*gap//d) + 1
            votes = (s-gap+1)//2
            if votes*price <= coins:
                break
            gap = s - 2*(coins//price)
        # The term for s is already counted. Sum the failed proposals after s.
        lost = min(gap-1, n-s)
        total += lost*keep + lost*(lost+1)//2
        s += gap
        if s <= n:
            keep = coins - votes*price
            total += keep
    return total


def solve():
    return sum(treasure(10**16, 10**k+1, 10**k+1) for k in range(1, 7)) % MOD


if __name__ == "__main__":
    print(f"{solve():09d}")

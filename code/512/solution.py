from functools import lru_cache


@lru_cache(None)
def solve(n):
    total = ((n+1)//2)**2
    # Remove odd multipliers greater than one, grouped by floor(n/d).
    d = 3
    while d <= n:
        q = n//d
        count = (n//q-d)//2+1
        total -= count*solve(q)
        d += 2*count
    return total


if __name__ == "__main__":
    print(solve(5*10**8))

def squares(n):
    return n*(n+1)*(2*n+1)//6


def solve(p, m):
    total = 0
    lo = 1
    while lo <= p//2:
        q = p//lo
        hi = p//q
        count = q-1
        linear = (lo+hi)*(hi-lo+1)//2
        quadratic = squares(hi)-squares(lo-1)
        total += count*((2*m+1)*linear-count*quadratic)
        lo = hi+1
    return total//2


if __name__ == "__main__":
    print(solve(10**6, 10**6))

def solve(n):
    mod = 1234567891
    result = 2 if n >= 3 else 1  # Only M(3) differs from 1 at odd periods.
    a, b = 0, 1
    for k in range(1, n//2+1):
        nxt = (a+b) % mod
        factor = b if k % 2 == 0 else (a+nxt) % mod
        result = result*factor % mod
        a, b = b, nxt
    return result


if __name__ == "__main__":
    print(solve(1000000))

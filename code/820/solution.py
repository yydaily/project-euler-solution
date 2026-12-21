def solve(n):
    total = 0
    for k in range(n//2+1, n+1):
        residue = pow(10, n, 10*k)
        # One residue covers k and all its successive exact halvings.
        d = k
        while True:
            total += residue//d % 10
            if d % 2:
                break
            d //= 2
    return total


if __name__ == "__main__":
    print(solve(10000000))

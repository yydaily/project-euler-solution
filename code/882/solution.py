def solve(n):
    if n == 0:
        return 0
    unit = 1 << n.bit_length()

    def weighted(x, v):
        total = x*v
        if x <= n//2:
            # Append a zero or a one to the binary representation of x.
            total += weighted(2*x, max(v//2, v-unit))
            if 2*x < n:
                total += weighted(2*x+1, v+unit)
        return total

    total = weighted(1, unit)
    return (total + unit - 1) // unit


if __name__ == "__main__":
    print(solve(100000))

def solve(n):
    unit = 1 << n.bit_length()
    value = [0] * (n + 1)
    total = 0
    for x in range(1, n + 1):
        low, high = 0, (n.bit_length() + 1) * unit
        bit = 1
        while bit <= x:
            y = (x // (bit * 2)) * bit + x % bit
            if x & bit:
                low = max(low, value[y])
            else:
                high = min(high, value[y])
            bit *= 2
        step = unit
        while (low // step + 1) * step >= high:
            step //= 2
        value[x] = (low // step + 1) * step
        total += x * value[x]
    return (total + unit - 1) // unit


if __name__ == "__main__":
    print(solve(100000))

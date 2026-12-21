def losing_pairs(n):
    m = n + 1
    total = 1 - m.bit_length()
    while m:
        bit = m & -m
        total += bit * (bit.bit_length() - 1)
        m -= bit
    return total


def solve():
    return losing_pairs(7**17)


if __name__ == "__main__":
    print(solve())

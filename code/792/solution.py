def valuation(n):
    m = n+1
    numerator, total = 1, 0
    mask = (1 << 64)-1
    for j in range(64):
        k = m+j
        if j:
            total *= k // (k & -k)
            numerator = numerator * (1-2*k) & mask
        shift = j + bin(k).count("1")
        total = (total + (numerator << shift)) & mask
        # Every later summand is divisible by 2^(j+2).
        if total & ((1 << (j+2))-1):
            return m + (total & -total).bit_length()-1
    raise ArithmeticError("Increase precision")


def solve(limit):
    return sum(valuation(i**3) for i in range(1, limit+1))


if __name__ == "__main__":
    print(solve(10000))

MOD = 1000000007


def solve(exponent, shifts):
    coeff = 1
    step = 1
    while step <= exponent:
        if exponent & step:
            coeff ^= (coeff << step) ^ (coeff << (3*step))
        step *= 2
    base = pow(2, 1 << shifts, MOD)
    value = 0
    for bit in bin(coeff)[2:]:
        value = (value*base + (bit == '1')) % MOD
    return value


if __name__ == "__main__":
    print(solve(6561, 52))

def smallest_permuted_multiple():
    lower = 1
    while True:
        # 6x must have as many digits as x.
        upper = (10 * lower - 1) // 6
        # x and 2x agree modulo 9, so 9 divides x. Each power of 10 is 1 mod 9.
        for x in range(lower + 8, upper + 1, 9):
            digits = sorted(str(x))
            if all(sorted(str(k * x)) == digits for k in range(2, 7)):
                return x
        lower *= 10


if __name__ == "__main__":
    print(smallest_permuted_multiple())

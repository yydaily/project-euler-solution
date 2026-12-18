def verify(modulus, divisor):
    squares = {k * k % modulus for k in range(modulus)}
    for m in range(modulus):
        for n in range(modulus):
            if (m * m + n * n) % modulus not in squares:
                continue
            area = m * n * (m * m - n * n)
            if area % divisor:
                raise ArithmeticError("Unexpected residue")


if __name__ == "__main__":
    # These exhaust all residue classes, regardless of the hypotenuse bound.
    verify(8, 4)
    verify(3, 3)
    verify(7, 7)
    # Every admissible area is divisible by lcm(6, 28) = 84.
    print(0)

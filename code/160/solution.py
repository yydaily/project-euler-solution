def solve(n):
    """Return the five digits for n with at least five excess twos in n!."""
    modulus = 5**5
    prefix = [1] * (modulus + 1)
    for i in range(1, modulus + 1):
        factor = i if i % 5 else 1
        prefix[i] = prefix[i - 1] * factor % modulus

    # Each complete block has product -1 modulo 5^5.
    unit = 1
    fives = 0
    while n:
        blocks, tail = divmod(n, modulus)
        if blocks % 2:
            unit = -unit
        unit = unit * prefix[tail] % modulus
        n //= 5
        fives += n

    # After cancelling the fives, at least five extra twos remain for 10^12.
    # Write the answer as 32*k and solve for k modulo 3125.
    return 32 * (unit * pow(2, -fives - 5, modulus) % modulus)


if __name__ == "__main__":
    print(f"{solve(10**12):05d}")

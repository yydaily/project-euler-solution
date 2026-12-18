def solve():
    total = 0
    for k in range(1, 10):
        divisor = 10 * k - 1
        modulus = 100_000 * divisor
        power = 10
        for length in range(2, 101):
            power = power * 10 % modulus
            for digit in range(k, 10):
                # Keep enough precision to divide exactly before taking five digits.
                numerator = digit * (power - 1) % modulus
                if numerator % divisor == 0:
                    total += numerator // divisor
    return total % 100_000


if __name__ == "__main__":
    print(f"{solve():05d}")

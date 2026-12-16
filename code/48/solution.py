MOD = 10**10


def last_ten_digits(limit):
    # Multiples of 10 contribute at least ten trailing zeros.
    return sum(pow(n, n, MOD) for n in range(1, limit + 1) if n % 10) % MOD


if __name__ == "__main__":
    print(f"{last_ten_digits(1000):010d}")

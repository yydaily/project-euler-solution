def solve(digits):
    power, wins = 1, 0
    for length in range(1, digits+1):
        losing = power - wins  # Includes zero.
        wins += 9 * (power if length % 2 else losing)
        power *= 10
    return wins


if __name__ == "__main__":
    print(solve(18))

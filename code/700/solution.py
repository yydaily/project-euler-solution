def coin_sum(step, modulus):
    total = 0
    while step:
        total += step
        # The first residues after each wrap form a sequence modulo step.
        step, modulus = -modulus % step, step
    return total


if __name__ == "__main__":
    print(coin_sum(1504170715041707, 4503599627370517))

def count(bits):
    # Binary strings without adjacent ones, separated by their final bit.
    zero, one = 1, 0
    for _ in range(bits):
        zero, one = zero + one, zero
    # Exclude zero and include 2**bits, which also has no adjacent ones.
    return zero + one


if __name__ == "__main__":
    print(count(30))

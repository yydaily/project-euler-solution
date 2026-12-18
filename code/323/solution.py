def expected(bits):
    total, missing = 0.0, 1.0
    for _ in range(64):
        total += 1 - (1 - missing)**bits
        missing /= 2
    return total


if __name__ == "__main__":
    print(f"{expected(32):.10f}")

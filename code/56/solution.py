def max_digit_sum():
    best = 0
    for a in range(1, 100):
        if a % 10 == 0:
            continue  # (10k)^b only appends zeros to k^b.

        power = 1
        for b in range(1, 100):
            power *= a
            best = max(best, sum(map(int, str(power))))
    return best


if __name__ == "__main__":
    print(max_digit_sum())

def digits(n):
    end = n + 9
    total = remainder = 0
    d = 3
    while d <= end:
        value = pow(10, end - d, d * 10**10)
        total += value // d
        remainder = 3 * remainder + value % d
        d *= 3
    return (total + remainder // (d // 3)) % 10**10


if __name__ == "__main__":
    print(f"{digits(10**16):010d}")

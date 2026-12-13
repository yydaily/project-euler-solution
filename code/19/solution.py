def is_sunday(y, m, d):
    # Zeller's congruence treats January and February as months 13 and 14 of the previous year.
    if m <= 2:
        m += 12
        y -= 1
    return (d + 1 + 2 * m + 3 * (m + 1) // 5 + y + y // 4 - y // 100 + y // 400) % 7 == 0


if __name__ == "__main__":
    sundays = sum(is_sunday(year, month, 1) for year in range(1901, 2001) for month in range(1, 13))
    print(sundays)

def perimeter_sum(limit):
    # x^2 - 3y^2 = 4. The first nondegenerate solution gives sides 5, 5, 6.
    x, y = 14, 8
    total = 0
    while True:
        delta = 1 if x % 3 == 2 else -1
        perimeter = x + 2 * delta
        if perimeter > limit:
            return total
        total += perimeter
        x, y = 2 * x + 3 * y, x + 2 * y


if __name__ == "__main__":
    print(perimeter_sum(1_000_000_000))

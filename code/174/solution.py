def count(limit):
    bound = limit // 4
    ways = bytearray(bound + 1)
    a = 1
    while a * (a + 1) <= bound:
        # Each pair a < b gives one frame with 4*a*b tiles.
        for product in range(a * (a + 1), bound + 1, a):
            if ways[product] < 11:
                ways[product] += 1
        a += 1
    return sum(1 <= value <= 10 for value in ways)


if __name__ == "__main__":
    print(count(1_000_000))

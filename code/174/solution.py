def count(limit):
    bound = limit // 4
    ways = bytearray(bound + 1)
    increment = bytes(min(value + 1, 11) for value in range(256))
    a = 1
    while a * (a + 1) <= bound:
        # Increment all products a*b with b > a, saturating at 11.
        start = a * (a + 1)
        ways[start::a] = ways[start::a].translate(increment)
        a += 1
    return len(ways) - ways.count(0) - ways.count(11)


if __name__ == "__main__":
    print(count(1_000_000))

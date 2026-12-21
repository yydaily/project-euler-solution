def turns(x, y):
    # The third hat is the sum. Follow the alternative worlds backwards.
    a, b, c = 0, 1, 2
    elapsed = 0
    while x != y:
        if x < y:
            x, y = y, x
            a, b = b, a
        q = (x - 1) // y
        x -= q * y
        elapsed += 3 * (q // 2)
        if q % 2:
            elapsed += (c - a) % 3
            a, c = c, a
    return elapsed + c + 1


def solve():
    return sum(turns(a**b, b**a) for a in range(1, 8) for b in range(1, 20))


if __name__ == "__main__":
    print(solve())

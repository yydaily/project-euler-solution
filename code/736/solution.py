def search(x, y, r, s):
    if x == y:
        return x if r + s == 0 else 0
    if ((x + r) << s) < (y << r) + s or ((y + s) << r) < (x << s) + r:
        return 0
    if r:
        result = search(x + 1, 2*y, r - 1, s)
        if result:
            return result
    return search(2*x, y + 1, r, s - 1) if s else 0


def solve():
    for k in range(46, 56):
        result = search(45, 90, k, k)
        if result:
            return result
    raise ValueError("No balanced path found")


if __name__ == "__main__":
    print(solve())

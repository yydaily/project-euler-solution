def solve():
    # After removing two trailing zeros, the square ends in 9.
    roots = [3, 7]
    place = 10
    for digit in (8, 7, 6):
        candidates = []
        for suffix in roots:
            for pair in range(100):
                root = pair * place + suffix
                if root * root // (10 * place) % 10 == digit:
                    candidates.append(root)
        roots = candidates
        place *= 100

    # The reduced square lies between 10^16 and 1.93 * 10^16.
    for prefix in range(10, 14):
        for suffix in roots:
            root = prefix * place + suffix
            if str(root * root)[::2] == "123456789":
                return 10 * root


if __name__ == "__main__":
    print(solve())

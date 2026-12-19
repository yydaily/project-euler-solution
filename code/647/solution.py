def main():
    limit = 1000000000000
    total = 0
    sides = 3
    while True:
        before = total
        k = 1
        factor = max(1, sides - 4)
        while True:
            root = 2 * (sides - 2) * k + 1
            if root > limit // root:
                break
            other = (sides - 2) * k + 1
            if 2 * limit // factor // factor // k < other:
                break
            total += root * root + factor * factor * k * other // 2
            k += 1
        if total == before:
            break
        sides += 2
    print(total)


if __name__ == "__main__":
    main()

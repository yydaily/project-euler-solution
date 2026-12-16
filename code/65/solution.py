def numerator(terms):
    # Numerators before and at the first convergent, [2].
    previous, current = 1, 2
    for i in range(2, terms + 1):
        coefficient = 2 * (i // 3) if i % 3 == 0 else 1
        previous, current = current, coefficient * current + previous
    return current


if __name__ == "__main__":
    print(sum(map(int, str(numerator(100)))))

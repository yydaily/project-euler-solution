def solve(rank):
    # Fractional logarithms relative to log10(1.23), scaled by 10^18.
    width = 3516573722837138
    up, down = 1879150140314262, 2331253109434583
    j, x = 90, 2794498318909637
    for _ in range(1, rank):
        if x+up < width:
            j += 196
            x += up
        elif x >= down:
            j += 289
            x -= down
        else:
            j += 485
            x += up-down
    return j


if __name__ == "__main__":
    print(solve(678910))

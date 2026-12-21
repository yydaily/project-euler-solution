def threshold(a, b):
    # a/b = X/(2-X). Enclose pi between consecutive billionths.
    scaled = a*a*10**9
    low = b*b*3141592653
    high = b*b*3141592654
    n = (4*scaled + 3*low - 1) // (4*low)
    if (3*n-2)*high >= 3*scaled:
        raise ValueError("Bounds do not certify the previous integer")
    return n


if __name__ == "__main__":
    print(threshold(19999, 1))

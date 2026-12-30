from math import isqrt


def length(n):
    radius = 1 << (n - 1)
    square = radius * radius
    diag = isqrt(square // 2)
    # Root plus the 2*radius - 1 mixed 2-by-2 blocks, when present.
    splits = 2 * radius if n >= 2 else 1
    for level in range(2, n):
        side = 1 << level

        def near(h):
            return min(radius >> level, (h >> level) + 1) + ((h + side - 1) >> level)

        def far(h):
            return (h >> level) + ((h + 1) >> level)

        # Count corner pairs with x <= diag. Multiples of side share one height.
        low = 0
        for x in range(0, diag + 1, side):
            h = isqrt(square - x*x)
            low += near(h)
            if x:
                low -= far(h)
            if x + 1 <= diag:
                low += near(isqrt(square - (x+1)**2))
            if x + side - 1 <= diag:
                low -= far(isqrt(square - (x+side-1)**2))
        # Reflect across the diagonal and remove the doubly counted squares.
        splits += 2 * low - near(diag)**2 + far(diag)**2
    return 7 * splits + 2


if __name__ == "__main__":
    print(length(24))

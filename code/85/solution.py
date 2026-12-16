def triangular(n):
    return n * (n + 1) // 2


def closest_area(target):
    area, best = 0, target
    width = 1
    while triangular(width) ** 2 < target + best:
        factor = triangular(width)
        # Find the first height whose rectangle count reaches the target.
        low = high = width
        while factor * triangular(high) < target:
            high *= 2
        while low < high:
            mid = (low + high) // 2
            if factor * triangular(mid) < target:
                low = mid + 1
            else:
                high = mid

        for height in range(max(width, low - 1), low + 1):
            error = abs(factor * triangular(height) - target)
            if error < best:
                area, best = width * height, error
        width += 1
    return area


if __name__ == "__main__":
    print(closest_area(2_000_000))

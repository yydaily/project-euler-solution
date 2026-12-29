def rectangles(width, height):
    count = width * (width + 1) * height * (height + 1) // 4
    m, M = min(width, height), max(width, height)
    # Sum all tilted sizes, correcting for the m odd numerators.
    return count + m * ((2 * M - m) * (4 * m * m - 1) - 3) // 6


print(sum(rectangles(w, h) for w in range(1, 48) for h in range(1, 44)))

def rectangles(width, height):
    count = width * (width + 1) * height * (height + 1) // 4
    # In doubled coordinates a tilted rectangle has a square bounding box.
    for s in range(2, 2 * min(width, height) + 1):
        positions = (2 * width - s + 1) * (2 * height - s + 1)
        count += (s - 1) * positions // 2
    return count


print(sum(rectangles(w, h) for w in range(1, 48) for h in range(1, 44)))

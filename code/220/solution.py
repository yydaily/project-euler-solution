def position(steps):
    if steps == 0:
        return 0, 0
    size, u, v = 1, 0, 1
    while size < steps:
        u, v = u + v, v - u
        size *= 2

    x = y = 0
    while steps < size:
        # Endpoint of the first half, in the current orientation.
        a, b = (u - v) // 2, (u + v) // 2
        if steps > size // 2:
            # Walk backward from the endpoint and rotate the shorter curve left.
            x, y = x + u, y + v
            steps = size - steps
            u, v = -b, a
        else:
            u, v = a, b
        size //= 2
    return x + u, y + v


if __name__ == "__main__":
    print(*position(10**12), sep=",")

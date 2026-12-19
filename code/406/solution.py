from math import fsum, sqrt


def cost(n, a, b):
    # Merge the two ordered lists of paths ending with a and b.
    paths = [(0, 0, 1)]
    i = j = 0
    capacity = 1
    while capacity < n:
        u, v, left = paths[i]
        x, y, right = paths[j]
        p, q = u + 1 - x, y + 1 - v
        price_a = p * abs(p) * a
        price_b = q * abs(q) * b
        if price_a <= price_b:
            i += 1
            if price_a == price_b:
                j += 1
                left += right
            paths.append((u + 1, v, left))
            capacity += left
        else:
            j += 1
            paths.append((x, y + 1, right))
            capacity += right
    u, v, _ = paths[-1]
    return u * sqrt(a) + v * sqrt(b)


if __name__ == "__main__":
    f, g = 1, 1
    values = []
    for k in range(1, 31):
        values.append(cost(10**12, k, f))
        f, g = g, f + g
    print(f"{fsum(values):.8f}")

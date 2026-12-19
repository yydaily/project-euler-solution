def support(direction, eps=1e-14):
    # Project the tree onto the real axis after rotating its base.
    level = [(0.0, direction)]
    best = 0.0
    while level:
        children = []
        for x, edge in level:
            if x + 10 * abs(edge) <= best + eps:
                continue
            top = x - edge.imag
            best = max(best, x, x + edge.real, top, top + edge.real)
            left = edge * (0.64 + 0.48j)
            children.append((top, left))
            children.append((top + left.real, edge - left))
        level = children
    return best


def area(eps=1e-14):
    width = support(1, eps) + support(-1, eps)
    height = support(1j, eps) + support(-1j, eps)
    return width * height


if __name__ == "__main__":
    print(f"{area():.10f}")

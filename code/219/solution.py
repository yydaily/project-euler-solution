def cost(size):
    remaining = size - 1
    # Number of nodes of cost d in the infinite binary tree.
    ways = [1]
    total = 0
    d = 0
    while remaining:
        if d > 0:
            ways.append(ways[d - 1] + (ways[d - 4] if d >= 4 else 0))
        take = min(remaining, ways[d])
        total += take * (d + 5)
        remaining -= take
        d += 1
    return total


if __name__ == "__main__":
    print(cost(10**9))

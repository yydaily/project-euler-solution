from operator import itemgetter


def best(n):
    # maps[k] processes a reversed block with k free bits.
    maps = []
    for d in range(n + 2):
        block = list(range(d, n + 1)) + [0] * d
        for k, left in enumerate(maps):
            maps[k] = block
            # Fetch all entries of the composed map in one call.
            block = itemgetter(*block)(left)
        if block.count(block[0]) == n + 1:
            return block[0]
        maps.append(block)


if __name__ == "__main__":
    print(sum(best(n) ** 3 for n in range(1, 1001)))

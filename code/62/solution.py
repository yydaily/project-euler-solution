def smallest_cube(target):
    n = 1
    cube = 1
    limit = 10
    while True:
        groups = {}
        while cube < limit:
            key = "".join(sorted(str(cube)))
            first, count = groups.get(key, (cube, 0))
            groups[key] = first, count + 1
            n += 1
            cube = n**3

        # Only a complete digit length gives the final size of each group.
        matches = (first for first, count in groups.values() if count == target)
        best = min(matches, default=None)
        if best is not None:
            return best
        limit *= 10


if __name__ == "__main__":
    print(smallest_cube(5))

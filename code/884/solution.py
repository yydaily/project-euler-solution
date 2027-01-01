from bisect import bisect_right


def solve(n):
    cubes = [0]
    sums = [0]

    def prefix(m):
        total = 0
        high = len(cubes)
        while m > 1:
            high = bisect_right(cubes, m, 1, high)
            m -= cubes[high - 1]
            total += sums[high - 1] + m
        return total

    root = 0
    while (root+1)**3 <= n:
        root += 1
    max_gap = 3*root*(root+1)+1
    total = 0
    for k in range(1, root+1):
        cube = k**3
        # Prefix queries use only block lengths, never the full upper bound.
        if cube <= max_gap:
            cubes.append(cube)
            sums.append(total)
        length = min(n-cube, 3*k*(k+1)+1)
        total += length + prefix(length)
    return total


if __name__ == "__main__":
    print(solve(10**17))

from bisect import bisect_right


def solve(n):
    cubes = [0, 1]
    sums = [0, 0]

    def prefix(m):
        total = 0
        high = len(cubes)
        while m > 1:
            high = bisect_right(cubes, m, 1, high)
            m -= cubes[high - 1]
            total += sums[high - 1] + m
        return total

    i = 2
    while i**3 <= n:
        length = i**3 - cubes[-1]
        sums.append(sums[-1] + length + prefix(length))
        cubes.append(i**3)
        i += 1
    return prefix(n)


if __name__ == "__main__":
    print(solve(10**17))

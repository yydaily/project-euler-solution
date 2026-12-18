def count(days):
    # Index by days late (0 or 1) and trailing absences (0, 1 or 2).
    ways = [[1, 0, 0], [0, 0, 0]]
    for _ in range(days):
        following = [[0] * 3 for _ in range(2)]
        for late, row in enumerate(ways):
            following[late][0] += sum(row)  # On time
            following[late][1:] = row[:2]  # Absent
        following[1][0] += sum(ways[0])  # First late day
        ways = following
    return sum(map(sum, ways))


if __name__ == "__main__":
    print(count(30))

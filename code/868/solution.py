def solve(target):
    rank = 0
    for size, c in enumerate(sorted(target), 1):
        pos = sum(x < c for x in target[:target.index(c)])
        rank = rank*size + (pos if rank % 2 else size-1-pos)
    return rank


if __name__ == "__main__":
    print(solve("NOWPICKBELFRYMATHS"))

def path_sum(n, k):
    total = n
    d = n - k
    while d:
        d &= d - 1
        total += k + d
    return total


def solve():
    return path_sum(10**17, 9**17)


if __name__ == "__main__":
    print(solve())

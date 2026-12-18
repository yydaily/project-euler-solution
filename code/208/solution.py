from math import comb


def closed_walks(n):
    # Each of the five edges between headings must be crossed n times.
    total = 0
    for j in range(n + 1):
        # Orders of exits with the last turn fixed at a non-start heading.
        left = comb(n - 1, j - 1) if j else 0
        right = comb(n - 1, j)
        # Last exits must form a tree pointing back to the starting heading.
        trees = sum(left**k * right**(4 - k) for k in range(5))
        total += comb(n, j) * trees
    return total


if __name__ == "__main__":
    print(closed_walks(70 // 5))

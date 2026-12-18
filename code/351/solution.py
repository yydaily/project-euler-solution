from functools import lru_cache


@lru_cache(None)
def visible(n):
    total = n * (n + 1) // 2
    left = 2
    while left <= n:
        q = n // left
        right = n // q
        total -= (right - left + 1) * visible(q)
        left = right + 1
    return total


def hidden(n):
    return 6 * (n * (n + 1) // 2 - visible(n))


if __name__ == "__main__":
    print(hidden(100000000))

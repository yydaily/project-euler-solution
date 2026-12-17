def sum_maxima(n):
    # Sum a(a-1) and subtract a once more for every even a.
    half = n // 2
    return n * (n - 1) * (n + 1) // 3 - half * (half + 1)


if __name__ == "__main__":
    print(sum_maxima(1000))

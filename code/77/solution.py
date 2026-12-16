def first_over(threshold):
    limit = 16
    while True:
        composite = [False] * (limit + 1)
        ways = [1] + [0] * limit
        for p in range(2, limit + 1):
            if composite[p]:
                continue
            for multiple in range(p * p, limit + 1, p):
                composite[multiple] = True
            for total in range(p, limit + 1):
                ways[total] += ways[total - p]

        for n in range(2, limit + 1):
            if ways[n] > threshold:
                return n
        limit *= 2


if __name__ == "__main__":
    print(first_over(5000))

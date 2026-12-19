def solve(limit):
    stay = [0.0] * (limit+1)
    expected = [0.0] * (limit+1)
    stay[1] = 1.0
    for n in range(2, limit+1):
        leave = future = 0.0
        weight = 1.0
        for j in range(n-1, 0, -1):
            weight /= n-j
            prob = j*stay[j]*weight/n
            leave += prob
            future += prob*expected[j]
        stay[n] = 1-leave
        # weight/n is the probability of starting fully sorted.
        expected[n] = (1 - weight/n + future) / leave
    return expected[limit]


if __name__ == "__main__":
    print(f"{solve(52):.8f}")

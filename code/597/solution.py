def solve(n, length):
    # Expected permutation signs for two possible locations of the finish.
    local = [1.0] * (n+1)
    race = [1.0] * (n+1)
    for size in range(1, n+1):
        for table, first in ((local, 40*size), (race, length-40*(n-size))):
            signed = 0.0
            for i in range(size):
                term = (first-40*i) * local[i] * table[size-1-i]
                signed += -term if i % 2 else term
            table[size] = signed / (size*(first-20*(size-1)))
    return (1 + race[n]) / 2


if __name__ == "__main__":
    print(f"{solve(13, 1800):.10f}")

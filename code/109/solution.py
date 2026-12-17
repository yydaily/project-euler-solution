from itertools import accumulate, combinations_with_replacement


def checkouts(limit):
    # Zero represents an unused slot. Equal scores on different beds stay distinct.
    scores = [0, 25, 50] + [i * m for i in range(1, 21) for m in (1, 2, 3)]
    doubles = {2 * i for i in range(1, 21)} | {50}
    finishes = list(accumulate(i in doubles for i in range(limit)))
    return sum(finishes[limit - 1 - a - b]
               for a, b in combinations_with_replacement(scores, 2) if a + b < limit)


if __name__ == "__main__":
    print(checkouts(100))

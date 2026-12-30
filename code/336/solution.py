from collections import Counter


def maximix(size, rank):
    letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"[:size]
    arrangements = [letters[:-3:-1]]
    for car in letters[-3::-1]:
        if car == 'A':
            # The last suffix reversal leaves the first letter untouched.
            counts = Counter(tail[-1] for tail in arrangements)
            for first in sorted(counts):
                group = counts[first] * (size - 2)
                if rank <= group:
                    arrangements = [tail for tail in arrangements if tail[-1] == first]
                    break
                rank -= group
        nxt = []
        for tail in arrangements:
            # Undo the full reversal, then a proper suffix reversal.
            rev = tail[::-1] + car
            for i in range(1, len(rev) - 1):
                nxt.append(rev[:i] + rev[i:][::-1])
        arrangements = nxt
    arrangements.sort()
    return arrangements[rank - 1]


if __name__ == "__main__":
    print(maximix(11, 2011))

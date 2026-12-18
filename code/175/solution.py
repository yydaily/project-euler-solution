def runs(p, q):
    # Undo each maximal run of equal bits, from right to left.
    lengths = []
    while q:
        if p > q:
            zeros = (p - 1) // q
            lengths.append(zeros)
            p -= zeros * q
        else:
            ones, q = divmod(q, p)
            lengths.append(ones)
    return lengths[::-1]


if __name__ == "__main__":
    print(*runs(123456789, 987654321), sep=",")

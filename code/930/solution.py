from math import cos, fsum, pi


def subtotal(n, limit):
    cost = [1 - cos(2*pi*k/n) for k in range(n)]

    def terms(length, last, copies, residue, gap, ways):
        # One last frequency is forced by the zero sum condition.
        if gap > 0:
            yield ways * (length+1) / (gap + cost[(-residue) % n])
        if length + 1 == limit:
            return
        for k in range(last, n):
            count = copies + 1 if k == last else 1
            yield from terms(length+1, k, count, (residue+k) % n,
                             gap + cost[k], ways * (length+1) // count)

    return fsum(terms(0, 0, 0, 0, 0, 1))


def solve(n, m):
    return fsum(subtotal(i, m) for i in range(2, n+1))


if __name__ == "__main__":
    print(f"{solve(12, 12):.12e}".replace("e+", "e"))

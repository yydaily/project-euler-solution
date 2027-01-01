from math import factorial


def solve(n):
    unit = factorial(n)
    best = n*unit

    def search(bounds):
        nonlocal best
        k = len(bounds)+1
        if k > n:
            best = min(best, sum(l for l, r in bounds))
            return
        width = unit//k
        first, last = 0, k-1
        for j, (lo, hi) in enumerate(bounds):
            cut = (j+1)*width
            if hi <= cut:
                first = j+1
            elif lo >= cut:
                last = min(last, j)
            if first > last:
                return

        row = [(lo, min(hi, (j+1)*width))
               for j, (lo, hi) in enumerate(bounds[:first])]
        row.append((first*width, (first+1)*width))
        for j in range(first, k-1):
            lo, hi = bounds[j]
            row.append((max(lo, (j+1)*width), hi))
        search(row)
        # Moving the insertion one slot only changes two intervals.
        for pos in range(first, last):
            cut = (pos+1)*width
            row[pos] = bounds[pos][0], cut
            row[pos+1] = cut, cut+width
            search(row)

    search([])
    return f"{best/unit:.12f}"


if __name__ == "__main__":
    print(solve(17))

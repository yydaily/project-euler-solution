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
        for pos in range(k):
            row = []
            for i in range(k):
                lo, hi = (0, unit) if i == pos else bounds[i-(i > pos)]
                lo, hi = max(lo, i*width), min(hi, (i+1)*width)
                if lo >= hi:
                    break
                row.append((lo, hi))
            else:
                search(row)

    search([])
    return f"{best/unit:.12f}"


if __name__ == "__main__":
    print(solve(17))

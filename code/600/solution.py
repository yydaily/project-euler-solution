from math import comb


def solve(n):
    # Replace every denominator by 1-z^12.
    coeff = [1]
    for step in (1, 2, 3, 4, 6):
        nxt = [0] * (len(coeff) + 12 - step)
        for i, value in enumerate(coeff):
            for shift in range(0, 12, step):
                nxt[i+shift] += value
        coeff = nxt
    return sum(c * comb((n-6-i)//12 + 4, 4)
               for i, c in enumerate(coeff) if i <= n-6 and (n-6-i) % 12 == 0)


if __name__ == "__main__":
    print(solve(55106))

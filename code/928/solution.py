from itertools import product
from collections import Counter
from functools import lru_cache

CHOOSE = (1, 4, 6, 4, 1)


def run(length, copies):
    return length * copies if length >= 3 else 0


@lru_cache(None)
def completions(length, copies):
    # Ten, jack, queen and king all contribute ten to the hand.
    table = Counter()
    for counts in product(range(5), repeat=4):
        size = score = 0
        ways = 1
        l, c = length, copies
        for x in counts:
            size += x
            ways *= CHOOSE[x]
            score += x * (x - 1)
            if x:
                l += 1
                c *= x
            else:
                score += run(l, c)
                l, c = 0, 1
        table[size, score + run(l, c)] += ways
    return table


def solve():
    loss = [max(x*(v+1-x) for x in range(5)) for v in range(11)]
    def visit(r, diff, length, copies, freq):
        if diff + run(length, copies) + 2*freq[15] > remaining[r] + 4*loss[max(0, 10-2*freq[5])]:
            return 0
        if r == 10:
            table = completions(length, copies)
            need = -diff - 2*freq[15]
            return sum(table[t, need + (10 - 2*freq[5])*t] for t in range(17))

        total = visit(r+1, diff + run(length, copies), 0, 1, freq)
        new = freq.copy()
        for x in range(1, 5):
            for s in range(15, r-1, -1):
                new[s] += new[s-r]
            gap = diff + x*(x-1) - r*x
            total += CHOOSE[x] * visit(r+1, gap, length+1, copies*x, new)
        return total

    remaining = [sum(loss[j] for j in range(i, 10)) for i in range(11)]
    return visit(1, 0, 0, 1, [1] + [0]*15) - 1


if __name__ == "__main__":
    print(solve())

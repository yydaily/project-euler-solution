from bisect import bisect_left
from math import prod


def solve(limit):
    pop = getattr(int, "bit_count", lambda x: bin(x).count("1"))
    powers = [3**i for i in range(limit.bit_length()+1)]
    # Equal low-bit states give the same side for any common high bits.
    prefixes = [0]
    bit = 1
    while bit <= limit:
        counts = {}
        kept = []
        for high in (0, bit):
            for low in prefixes:
                n = low+high
                if n > limit:
                    break
                key = pop(n), pop(3*n), pop(n+1), 3*n//(2*bit), (n+1)//(2*bit)
                count = counts.get(key, 0)
                if count < 4:
                    kept.append(n)
                    counts[key] = count+1
        prefixes = kept
        bit *= 2

    sides = []
    best = perimeter = total = 0
    previous = 1
    for n in prefixes[1:]:
        total += (n-previous)*perimeter
        previous = n
        x = (1 << pop(3*n)) + powers[pop(n)] + pop(n+1)
        i = bisect_left(sides, x)
        if i+3 >= len(sides) or sides[i+3] != x:
            sides.insert(i, x)
            # Only new blocks of four containing x can improve the maximum.
            for j in range(max(i-3, 0), min(i+1, len(sides)-3)):
                block = sides[j:j+4]
                p = sum(block)
                if p <= 2*block[-1]:
                    continue
                score = prod(p-2*y for y in block)
                if (score, p) > (best, perimeter):
                    best, perimeter = score, p
    return total+(limit-previous+1)*perimeter


if __name__ == "__main__":
    print(solve(3000000))

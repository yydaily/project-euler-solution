from math import isqrt


def count_unique(limit):
    n = limit - 1
    root = isqrt(n)
    # Store distinct values of n // i in decreasing order.
    bounds = [n // i for i in range(1, n // (root + 1) + 1)]
    bounds.extend(range(root, 0, -1))
    one = {x: (x - 1) // 4 for x in bounds}
    three = {x: (x + 1) // 4 for x in bounds}

    for p in range(3, root + 1, 2):
        base1, base3 = one[p - 1], three[p - 1]
        if one[p] == base1 and three[p] == base3:
            continue
        # Multiplication by 3 mod 4 swaps the two residue classes.
        target1, target3 = (one, three) if p % 4 == 1 else (three, one)
        square = p * p
        for x in bounds:
            if x < square:
                break
            q = x // p
            target1[x] -= one[q] - base1
            target3[x] -= three[q] - base3

    count = three.get(n, 0)
    for factor in (4, 16):
        if n >= factor:
            bound = n // factor
            count += 1 + one[bound] + three[bound]
    return count


print(count_unique(50_000_000))

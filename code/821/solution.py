MASKS = (0, 1, 2, 4, 5)


def strip(limit, step, cross):
    # Costs for each possible last column of the 3 by 3 corner.
    cost = [0]*6
    sizes = []
    while limit:
        sizes.append(1 + (limit >= cross) + (limit >= cross*cross))
        limit //= step
    for size in reversed(sizes):
        full = (1 << size)-1
        cost = [min(cost[b] + bin(full & ~(a | b | (2*b))).count('1')
                    for b in MASKS if b <= full and not a & (b | 2*b))
                for a in range(6)]
    return cost


def loss(limit):
    # A feasible cover gives an upper bound on the number of holes.
    if limit < 54:
        return int(limit >= 6) + int(limit >= 24)
    holes = 0
    for start, ratio in ((6, 8), (9, 27)):
        while start <= limit:
            holes += 1
            start *= ratio
    return holes


def boundary(limit):
    right = strip(limit//8, 2, 3)
    top = strip(limit//27, 3, 2)
    full = sum(1 << (3*i+j) for i in range(3) for j in range(3)
               if (2**i)*(3**j) <= limit)
    best = 100
    for a in MASKS:
        for b in MASKS:
            if a & (b | 2*b):
                continue
            for c in MASKS:
                marked = a | b << 3 | c << 6
                if b & (c | 2*c) or marked & ~full:
                    continue
                cover = marked | (marked << 3) | ((marked & 0o333) << 1)
                row = (a >> 2) | ((b >> 2) << 1) | ((c >> 2) << 2)
                cost = bin(full & ~cover).count('1') + right[c] + top[row]
                best = min(best, cost)
    return best


def solve(n):
    total = n
    two = 1
    while two <= n:
        v = two
        while v <= n:
            if loss(v) > loss(v-1):
                assert boundary(v) == loss(v)
                q = n//v
                total -= q - q//2 - q//3 + q//6
            v *= 3
        two *= 2
    return total


if __name__ == "__main__":
    print(solve(10**16))

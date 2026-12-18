from heapq import heappop, heappush


def alexandrian(rank):
    # d <= e, d*e = p*p+1. Both children have a larger product.
    queue = [(6, 1, 1, 2)]
    last = 0
    while queue:
        value, p, d, e = heappop(queue)
        if value != last:
            rank -= 1
            if rank == 0:
                return value
            last = value
        for a in (d, e):
            q = p + a
            other = d + e + 2 * p
            heappush(queue, (q * (q + a) * (q + other), q, a, other))


if __name__ == "__main__":
    print(alexandrian(150_000))

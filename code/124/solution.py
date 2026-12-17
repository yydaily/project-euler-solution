limit = 100_000
rad = [1] * (limit + 1)
for p in range(2, limit + 1):
    if rad[p] == 1:
        for n in range(p, limit + 1, p):
            rad[n] *= p

count = [0] * (limit + 1)
for n in range(1, limit + 1):
    count[rad[n]] += 1

# Skip whole groups, then resolve ties in increasing order of n.
rank, value = 10_000, 1
while rank > count[value]:
    rank -= count[value]
    value += 1
for n in range(1, limit + 1):
    if rad[n] == value:
        rank -= 1
        if rank == 0:
            print(n)
            break

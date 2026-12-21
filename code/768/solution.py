from collections import defaultdict


def multiply(a, b):
    result = [0]*len(a)
    for i, x in enumerate(a):
        for j in range(len(a)-i):
            result[i+j] += x*b[j]
    return result


def solve(n, m):
    x = (1, 0, -1, -1, 0, 1)
    y = (0, 1, 1, 0, -1, -1)
    groups = defaultdict(lambda: [0]*(m+1))
    for mask in range(64):
        bits = [i for i in range(6) if mask >> i & 1]
        if len(bits) <= m:
            key = sum(x[i] for i in bits), sum(y[i] for i in bits)
            groups[key][len(bits)] += 1

    unit = [1] + [0]*m
    block = groups[0, 0]
    size = 6
    if n % 5 == 0:
        size = 30
        block = [0]*(m+1)
        for poly in groups.values():
            square = multiply(poly, poly)
            fifth = multiply(multiply(square, square), poly)
            block = [a+b for a, b in zip(block, fifth)]
    result = unit
    for _ in range(n//size):
        result = multiply(result, block)
    return result[m]


if __name__ == "__main__":
    print(solve(360, 20))

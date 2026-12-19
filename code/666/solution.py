def solve(k, m):
    counts = [[0]*5 for _ in range(k)]
    r = 306
    for row in counts:
        for _ in range(m):
            row[r % 5] += 1
            r = r*r % 10007

    a = [0.0]*k
    while True:
        b = [0.0]*k
        for i, (c0, c1, c2, c3, c4) in enumerate(counts):
            x = a[i]
            b[i] = (c0 + c1*x*x + c2*a[2*i % k] +
                    c3*a[(i*i+1) % k]**3 + c4*x*a[(i+1) % k])/m
        if max(abs(x-y) for x, y in zip(a, b)) < 1e-14:
            return b[0]
        a = b


if __name__ == "__main__":
    print(f"{solve(500, 10):.8f}")

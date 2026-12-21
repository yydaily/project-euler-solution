def root(z, target):
    y = 1.5
    for _ in range(10):
        y -= ((y + z) * (y*y + z*z) - target) / ((y + z)**2 + 2*y*y)
    return y


def chains(r, n):
    left = [r, root(-1, 4*r**3)]
    right = [1, root(-r, 4)]
    for side in (left, right):
        for _ in range(2, n):
            side.append(side[-1] * root(side[-2] / side[-1], 4))
    return left, right


def solve(n):
    if n == 3:
        return 1.0
    def search(a, b, low, high):
        la, ra = low
        lb, rb = high
        scale = lb[1] / la[1]
        possible = []
        for i in range(1, n-1):
            j = n-2-i
            if lb[i] / scale <= rb[j] + 1e-10 and la[i] * scale >= ra[j] - 1e-10:
                possible.append(i)
        if not possible:
            return 0
        mid = (a + b) / 2
        data = chains(mid, n)
        if b - a > 1e-10:
            return max(search(a, mid, low, data), search(mid, b, data, high))
        left, right = data
        best = 0
        for i in possible:
            j = n - 2 - i
            x = [-v / left[i] for v in reversed(left[:i+1])]
            x += [v / right[j] for v in right[:j+1]]
            area = 2 - sum((v-u)*(u**4+v**4)/2 for u, v in zip(x, x[1:]))
            best = max(best, area)
        return best

    return search(0, 1, chains(0, n), chains(1, n))


if __name__ == "__main__":
    print(f"{solve(101):.9f}")

USERS = 1_000_000


def numbers():
    window = [(100003 - 200003 * k + 300007 * k**3) % USERS for k in range(1, 56)]
    yield from window
    i = 0
    while True:
        # Slot i still holds S(k-55), and i+31 holds S(k-24).
        window[i] = (window[i] + window[(i + 31) % 55]) % USERS
        yield window[i]
        i = (i + 1) % 55


def solve():
    # Each root stores the negative size of its component.
    parent = [-1] * USERS

    def find(x):
        while parent[x] >= 0:
            if parent[parent[x]] >= 0:
                parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    pm = 524287
    calls = 0
    stream = numbers()
    while -parent[pm] < 990000:
        a, b = next(stream), next(stream)
        if a == b:
            continue
        calls += 1
        a, b = find(a), find(b)
        if a == b:
            continue
        if parent[a] > parent[b]:
            a, b = b, a
        parent[a] += parent[b]
        parent[b] = a
        if pm == b:
            pm = a
    return calls


if __name__ == "__main__":
    print(solve())

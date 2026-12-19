MOD = 10**8


def guest(f, r):
    a = f // 2
    first = 1 if f == 1 else 2 * a * (f - a)
    root = 2 if f == 1 else 2 * a + 1
    pairs = (r - 1) // 2
    odd = first + pairs * (2 * root + 2 * pairs - 1)
    return odd if r % 2 else (root + 2 * pairs)**2 - odd


if __name__ == "__main__":
    target = 2**27 * 3**12
    floors = (2**a * 3**b for a in range(28) for b in range(13))
    print(sum(guest(f, target // f) for f in floors) % MOD)

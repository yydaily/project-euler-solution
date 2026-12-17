from pathlib import Path


def special(a):
    a.sort()
    small, large = a[0], 0
    for k in range(1, (len(a) + 1) // 2):
        small += a[k]
        large += a[-k]
        if small <= large:
            return False

    sums = 1  # Only the empty subset has been seen.
    for x in a:
        shifted = sums << x
        if sums & shifted:
            return False
        sums |= shifted
    return True


with Path(__file__).with_name("in").open() as data:
    sets = (list(map(int, line.split(","))) for line in data if line.strip())
    print(sum(sum(a) for a in sets if special(a)))

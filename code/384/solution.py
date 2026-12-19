from functools import lru_cache


@lru_cache(None)
def count(level, second, target):
    # A(m+1) = A(m) B(m), B(m+1) = A(m) -B(m).
    if level == 0:
        return int(target == 1)
    if abs(target) > 4 << (level//2):
        return 0
    shift = 1 << (level//2)
    right = shift-target if second else target-shift
    return count(level-1, False, target) + count(level-1, True, right)


def locate(target, rank):
    level = 0
    while count(level, False, target) < rank:
        level += 1
    index, second = 0, False
    while level:
        left = count(level-1, False, target)
        if rank <= left:
            second = False
        else:
            rank -= left
            index += 1 << (level-1)
            shift = 1 << (level//2)
            target = shift-target if second else target-shift
            second = True
        level -= 1
    return index


def solve():
    total = 0
    a, b = 1, 1
    for _ in range(2, 46):
        a, b = b, a+b
        total += locate(b, a)
    return total


if __name__ == "__main__":
    print(solve())

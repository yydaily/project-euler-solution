def possible(x, target):
    if x <= target:
        return x == target
    if x < 10*(target-9):
        # Only a cut immediately after the leading digit can still work.
        place = 1
        while 10*place <= x:
            place *= 10
        return x//place + x%place == target
    last = -1
    scale = 10
    while scale <= x:
        prefix, suffix = divmod(x, scale)
        if suffix > target:
            break
        if suffix != last and prefix + suffix >= target and possible(prefix, target - suffix):
            return True
        last = suffix
        scale *= 10
    return False


def solve(limit):
    total = 0
    for start in range(9, limit + 1, 9):
        for root in (start, start + 1):
            if root <= limit and possible(root * root, root):
                total += root * root
    return total


if __name__ == "__main__":
    print(solve(10**6))

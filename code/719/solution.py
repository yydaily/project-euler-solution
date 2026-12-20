def possible(x, target):
    if x <= target:
        return x == target
    scale = 10
    while scale <= x:
        prefix, suffix = divmod(x, scale)
        if suffix > target:
            break
        if prefix + suffix >= target and possible(prefix, target - suffix):
            return True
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

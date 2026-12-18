def window(x, length):
    text = str(x)
    end = len(text) + length - 1
    while len(text) < end:
        x += 1
        text += str(x)
    return text[:end]


def occurrences(target, width, stop):
    """Count starts in width-digit numbers strictly below stop."""
    first = 10**(width - 1)
    length = len(target)
    total = 0
    # Include all matches beginning in 99...9 separately, since its successor grows.
    if stop == 10 * first:
        stop -= 1
        text = window(stop, length)
        total += sum(text.startswith(target, i) for i in range(width))

    # The target lies wholly inside x, followed by 'tail' free digits.
    for tail in range(width - length + 1):
        scale = 10**tail
        period = scale * 10**length
        offset = int(target) * scale

        def before(bound):
            cycles, rest = divmod(bound, period)
            return cycles * scale + min(scale, max(0, rest - offset))

        total += before(stop) - before(first)

    # Exactly j target digits form a suffix of x. The rest starts at x + 1.
    for j in range(1, min(length - 1, width) + 1):
        if target[j] == "0":
            continue
        suffix = int(target[:j])
        step = 10**j
        rest = target[j:]
        if len(rest) >= width:
            x = int(rest[:width]) - 1
            if first <= x < stop and x % step == suffix and window(x, length).startswith(target, width - j):
                total += 1
        else:
            scale = 10**(width - len(rest))
            start = int(rest) * scale - 1
            low, high = max(first, start), min(stop, start + scale)
            x = low + (suffix - low) % step
            if x < high:
                total += 1 + (high - 1 - x) // step
    return total


def position(n):
    target = str(n)
    rank = n
    width = first = 1
    skipped = 0
    while True:
        count = occurrences(target, width, first * 10)
        if rank <= count:
            break
        rank -= count
        skipped += 9 * first * width
        width += 1
        first *= 10

    low, high = first, first * 10
    while low + 1 < high:
        mid = (low + high) // 2
        if occurrences(target, width, mid) < rank:
            low = mid
        else:
            high = mid
    rank -= occurrences(target, width, low)
    text = window(low, len(target))
    for i in range(width):
        if text.startswith(target, i):
            rank -= 1
            if rank == 0:
                return skipped + (low - first) * width + i + 1
    raise ValueError("No matching position")


if __name__ == "__main__":
    print(sum(position(3**k) for k in range(1, 14)))

from functools import lru_cache


@lru_cache(None)
def jump(scale, prefix, offset):
    # Finish the current decimal block, retaining the carry past its end.
    if scale == 1:
        return prefix, 1
    unit = scale//10
    steps = 0
    while offset < scale:
        digit, low = divmod(offset, unit)
        end, count = jump(unit, prefix+digit, low)
        offset = digit*unit+end
        steps += count
    return offset, steps


def solve(n):
    value, left = 1, n-1
    scale = 10**17
    while left:
        high, low = divmod(value, scale)
        end, count = jump(scale, sum(map(int, str(high))), low)
        if count <= left:
            value = high*scale+end
            left -= count
        else:
            scale //= 10
    return value


if __name__ == "__main__":
    print(solve(10**15))

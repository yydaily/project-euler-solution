def solve(prefix, limit):
    start, step = 0, 1
    value, stride = 0, 1
    for op in prefix:
        residue, scale, offset = {'D': (0, 1, 0), 'U': (1, 4, 2), 'd': (2, 2, -1)}[op]
        # Among three lifts, exactly one has the required residue.
        t = (residue - value) * (stride % 3) % 3
        start += t * step
        step *= 3
        value = (scale * (value + t * stride) + offset) // 3
        stride *= scale
    return start + max(0, (limit - start) // step + 1) * step


if __name__ == "__main__":
    print(solve("UDDDUdddDDUDDddDdDddDDUDDdUUDd", 10**15))

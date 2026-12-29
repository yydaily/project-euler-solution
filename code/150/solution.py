def minimum_sum(rows):
    # One unsigned field per column, wide enough to reserve a comparison bit.
    bound = (rows * (rows + 1) // 2) << 19
    size = (bound.bit_length() + 2 + 7) // 8  # Whole bytes, including two spare bits.
    bits = 8 * size
    bias = 1 << (bits - 2)
    prefix = []
    t = 0
    for width in range(1, rows + 1):
        value = bias
        row = [value.to_bytes(size, "little")]
        for _ in range(width):
            t = (615949 * t + 797807) % (1 << 20)
            value += t - (1 << 19)
            row.append(value.to_bytes(size, "little"))
        prefix.append(int.from_bytes(b"".join(row), "little"))

    best = (prefix[0] >> bits) - bias
    ones = 0
    for top in range(rows):
        ones = (ones << bits) + 1
        mask = (1 << ((top + 1) * bits)) - 1
        totals = bias * ones
        guards = 2 * totals
        offset = (bias - best) * ones
        for bottom in range(top, rows):
            row = prefix[bottom]
            width = bottom - top + 1
            # Add the right prefix first to avoid borrowing between fields.
            totals = totals + (row >> (bits * width)) - (row & mask)
            # The comparison bit is clear wherever the new sum beats best.
            if ((totals + offset) & guards) != guards:
                data = totals.to_bytes((top + 1) * size, "little")
                best = min(
                    int.from_bytes(data[i:i + size], "little")
                    for i in range(0, len(data), size)
                ) - bias
                offset = (bias - best) * ones
    return best


print(minimum_sum(1000))

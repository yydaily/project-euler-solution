def block_table(width):
    # The oldest 'width' bits and the newest bit determine the whole block.
    table = []
    for key in range(1 << (width + 1)):
        bit = key & 1
        bits = count = 0
        for k in range(width, 0, -1):
            bit ^= (key >> k) & 1
            bits = (bits << 1) | bit
            count += bit
        table.append((bits, count))
    return table


def term(v, index):
    # Before 2v+2 the odd terms are v, v+2, ..., 2v+1.
    ones = (v + 3) // 2
    if index == 1:
        return 2
    if index <= ones + 1:
        return v + 2 * (index - 2)
    if index == ones + 2:
        return 2 * v + 2

    # The only even terms are 2 and 2v+2 (Schmerl and Spiegel).
    mask = (1 << (v + 1)) - 1
    initial = (1 << ones) - 1
    width = min(10, v + 1)
    shift = v + 1 - width
    table = block_table(width)

    # A block can overshoot the first return by up to width - 1 steps.
    prefix = {}
    state = initial
    hits = 0
    for step in range(width):
        prefix[state] = (step, hits)
        bit = (state ^ (state >> v)) & 1
        state = ((state << 1) & mask) | bit
        hits += bit

    steps = width
    while state not in prefix:
        bits, count = table[((state >> shift) << 1) | (state & 1)]
        state = ((state << width) & mask) | bits
        hits += count
        steps += width
    extra_steps, extra_hits = prefix[state]
    steps -= extra_steps
    hits -= extra_hits

    cycles, offset = divmod(index - ones - 3, hits)
    value = 2 * v + 1 + 2 * steps * cycles
    state = initial
    while True:
        bits, count = table[((state >> shift) << 1) | (state & 1)]
        if count > offset:
            break
        state = ((state << width) & mask) | bits
        value += 2 * width
        offset -= count
    while offset >= 0:
        bit = (state ^ (state >> v)) & 1
        state = ((state << 1) & mask) | bit
        value += 2
        offset -= bit
    return value


if __name__ == "__main__":
    print(sum(term(v, 10**11) for v in range(5, 22, 2)))

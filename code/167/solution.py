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
    state = initial
    steps = hits = 0
    while True:
        bit = (state ^ (state >> v)) & 1
        state = ((state << 1) & mask) | bit
        hits += bit
        steps += 1
        if state == initial:
            break

    cycles, offset = divmod(index - ones - 3, hits)
    value = 2 * v + 1 + 2 * steps * cycles
    while offset >= 0:
        bit = (state ^ (state >> v)) & 1
        state = ((state << 1) & mask) | bit
        value += 2
        offset -= bit
    return value


if __name__ == "__main__":
    print(sum(term(v, 10**11) for v in range(5, 22, 2)))

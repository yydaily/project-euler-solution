from collections import defaultdict


def extend(state, suits):
    # Every extension reads the old state, so a rank can only be used once.
    result = state
    for suit, free in zip((1, 2, 4, 8), (0x5555, 0x3333, 0x0F0F, 0x00FF)):
        if suits & suit:
            result |= (state & free) << suit
    return result


def counts():
    # Bit m is set when suit subset m can be matched to distinct ranks.
    dp = {(1, 0): 1}
    choices = [(s, bin(s).count("1")) for s in range(16)]
    for _ in range(13):
        nxt = defaultdict(int)
        for (state, n), ways in dp.items():
            for suits, size in choices:
                if n + size <= 13:
                    nxt[extend(state, suits), n + size] += ways
        dp = nxt
    result = [0] * 14
    for (state, n), ways in dp.items():
        if state & (1 << 15):
            result[n] += ways
    return result


if __name__ == "__main__":
    print(sum(counts()[4:]))

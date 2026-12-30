from math import isqrt


def solve(limit):
    ways = bytearray(limit)
    ways[0] = 1
    three = 1
    while three < limit:
        nxt = ways.copy()
        value, step = three, 2
        while value < limit:
            # Each byte is at most 2, so this addition has no carries.
            block = ways[value::step]
            length = len(block)
            old = int.from_bytes(block, "little")
            added = int.from_bytes(ways[:length], "little")
            nxt[value::step] = (old + added).to_bytes(length, "little")
            value *= 2
            step *= 2
        ways = nxt.translate(bytes([0, 1] + [2] * 254))
        three *= 3

    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            composite[p*p::p] = b"\x01" * ((limit - 1) // p - p + 1)
    return sum(p for p in range(2, limit) if not composite[p] and ways[p] == 1)


if __name__ == "__main__":
    print(solve(1000000))

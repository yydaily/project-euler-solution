SEED = 14025256
MODULUS = 20300713


def period():
    digits = bytearray()
    value = SEED
    while True:
        digits.extend(str(value).encode())
        value = value * value % MODULUS
        if value == SEED:
            return digits.translate(bytes.maketrans(b"0123456789", bytes(range(10))))


if hasattr(int, "bit_count"):
    popcount = int.bit_count
else:
    # Python 3.9 and earlier.
    counts = bytes(bin(i).count("1") for i in range(256))

    def popcount(bits):
        return sum(bits.to_bytes((bits.bit_length() + 7) // 8, "little").translate(counts))


def solve(limit):
    digits = period()
    size = sum(digits)
    packed = bytearray((size + 7) // 8)
    end = -1
    for digit in digits:
        end += digit
        packed[end >> 3] |= 1 << (end & 7)

    # Bit k-1 marks a possible positive digit sum k from position 1.
    ends = int.from_bytes(packed, "little")
    full, tail = divmod(limit, size)
    remaining = (1 << size) - 1
    extra = (1 << tail) - 1
    total = offset = 0
    for pos, digit in enumerate(digits, 1):
        if pos == 1 or digits[pos - 2]:
            # Rotate the prefix sums so the current position becomes the origin.
            wrap = ends & ((1 << offset) - 1)
            reached = remaining & ((ends >> offset) | (wrap << (size - offset)))
            remaining ^= reached
            total += pos * (full * popcount(reached) + popcount(reached & extra))
            if not remaining:
                break
        offset += digit
    return total


if __name__ == "__main__":
    print(solve(2 * 10**15))

def count(rows):
    ways = [1]
    for _ in range(rows):
        # Prepend the new leftmost colour as the least significant ternary digit.
        ways = [value for value in ways for _ in range(3)]
        stride = 3
        while stride < len(ways):
            for start in range(0, len(ways), 3 * stride):
                for offset in range(stride):
                    pos = start + offset
                    left = offset // (stride // 3)
                    old = ways[pos:pos + 3 * stride:stride]
                    total = sum(old)
                    # Replace the upper neighbour by the new right neighbour.
                    for right in range(3):
                        ways[pos + right * stride] = old[left] + (
                            total if left == right else old[right]
                        )
            stride *= 3
    return sum(ways)


if __name__ == "__main__":
    print(count(8))

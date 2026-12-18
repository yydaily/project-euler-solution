def solve(n):
    size = 1 << n

    def visit(word, seen, remaining):
        if not remaining:
            # The last n-1 bits must match the initial zero prefix.
            return word >> (n - 1) if word & (size // 2 - 1) == 0 else 0
        total = 0
        for bit in (0, 1):
            child = (word << 1) | bit
            flag = 1 << (child & (size - 1))
            if not seen & flag:
                total += visit(child, seen | flag, remaining - 1)
        return total

    return visit(0, 1, size - 1)


if __name__ == "__main__":
    print(solve(5))

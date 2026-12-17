def fixed_sum(digit):
    def search(start, size, places, hits, before):
        # All numbers in this block share a prefix containing 'hits' copies.
        if size == 1:
            return start if before + hits == start else 0

        width = size // 10
        suffix_hits = (places - 1) * (width // 10)
        total = 0
        for next_digit in range(10):
            count = hits + (next_digit == digit)
            after = before + count * width + suffix_hits
            # The cumulative count is nondecreasing throughout the block.
            if before < start + width and after >= start:
                total += search(start, width, places - 1, count, before)
            start += width
            before = after
        return total

    return search(0, 10**11, 11, 0, 0)


if __name__ == "__main__":
    print(sum(fixed_sum(d) for d in range(1, 10)))

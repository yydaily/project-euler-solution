from collections import Counter


def is_candidate(first_sum):
    value = first_sum
    # The first addition has already happened. Check sums 1 through 50.
    for step in range(1, 51):
        digits = str(value)
        reversed_digits = digits[::-1]
        if digits == reversed_digits:
            return False
        if step < 50:
            value += int(reversed_digits)
    return True


if __name__ == "__main__":
    # Equal first sums have identical remaining steps. Count every starting number.
    frequency = Counter(n + int(str(n)[::-1]) for n in range(1, 10_000))
    print(sum(count for total, count in frequency.items() if is_candidate(total)))

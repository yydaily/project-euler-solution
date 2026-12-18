MOD = 3**15


def solve():
    # All strings of the current width, including leading zeros, by digit sum.
    count, total = [1], [0]
    answer, place = 45, 1
    for _ in range(23):
        new_count = [0] * (len(count) + 9)
        new_total = [0] * len(new_count)
        for s, c in enumerate(count):
            for digit in range(10):
                new_count[s + digit] = (new_count[s + digit] + c) % MOD
                new_total[s + digit] = (new_total[s + digit] + 10 * total[s] + digit * c) % MOD

        place = place * 10 % MOD
        for s, rc in enumerate(new_count):
            # Remove strings starting with zero only from the left half.
            lc, ls = rc, new_total[s]
            if s < len(count):
                lc -= count[s]
                ls -= total[s]
            left = ls * rc * place
            right = lc * new_total[s]
            even = left + right
            odd = 100 * left + 10 * right + 45 * lc * rc * place
            answer = (answer + even + odd) % MOD
        count, total = new_count, new_total
    return answer


if __name__ == "__main__":
    print(solve())

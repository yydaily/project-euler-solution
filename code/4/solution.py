def largest_palindrome_product():
    # 143 * 707 = 101101, so the largest palindrome has six digits.
    for half in range(999, 99, -1):
        digits = str(half)
        palindrome = int(digits + digits[::-1])

        # Every even-length palindrome is divisible by 11.
        # One factor must be a multiple of 11, and the other is at most 999.
        for factor in range(990, 99, -11):
            if factor * 999 < palindrome:
                break
            if palindrome % factor == 0:
                return palindrome


if __name__ == "__main__":
    print(largest_palindrome_product())

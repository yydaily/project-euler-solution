BELOW_TWENTY = (
    "", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
    "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
)
TENS = ("", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety")


def letter_count(n):
    if n == 1000:
        return len("one") + len("thousand")

    hundreds, remainder = divmod(n, 100)
    count = 0
    if hundreds:
        count = len(BELOW_TWENTY[hundreds]) + len("hundred")
        if remainder:
            count += len("and")

    if remainder < 20:
        return count + len(BELOW_TWENTY[remainder])
    tens, ones = divmod(remainder, 10)
    return count + len(TENS[tens]) + len(BELOW_TWENTY[ones])


if __name__ == "__main__":
    print(sum(letter_count(n) for n in range(1, 1001)))

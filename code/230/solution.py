from bisect import bisect_left

A = "1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679"
B = "8214808651328230664709384460955058223172535940812848111745028410270193852110555964462294895493038196"


def digit(position, lengths):
    term = bisect_left(lengths, position)
    while term >= 2:
        # Positions are one-based, including the last digit of the left word.
        left = lengths[term - 2]
        if position <= left:
            term -= 2
        else:
            position -= left
            term -= 1
    return (A if term == 0 else B)[position - 1]


if __name__ == "__main__":
    positions = [(127 + 19 * n) * 7**n for n in range(18)]
    lengths = [len(A), len(B)]
    while lengths[-1] < positions[-1]:
        lengths.append(lengths[-2] + lengths[-1])
    print("".join(digit(pos, lengths) for pos in reversed(positions)))

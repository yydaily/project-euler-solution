def solve(limit):
    def visit(b, c, delta):
        # Twice the area equals b*c + delta. Children have a larger maximum.
        twice = b*c + delta
        total = twice//2
        plus = twice + b*c
        for x, y, q in ((b, c, plus), (c, b, plus), (c, -b, delta)):
            z = 2*x*q + y
            if x*z + q <= 2*limit:
                total += visit(x, z, q)
        return total

    answer, b = 0, 2
    while b*(2*b*b + 1) <= 2*limit:
        answer += visit(b, 2*b*b, b)
        b += 2
    return answer


if __name__ == "__main__":
    print(solve(10**10))

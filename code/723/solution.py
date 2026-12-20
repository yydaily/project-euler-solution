def solve(exponents):
    first = second = third = square_sum = even_sum = 1
    for bound in exponents:
        a = b = c = u = v = 0
        for t in range(1, bound + 2):
            a += t
            b += t*t
            c += t**3
            u += t * (2*t*t + 1) // 3
            v += (t*t + 1) // 2
        first *= a
        second *= b
        third *= c
        square_sum *= u
        even_sum *= v
    return 8*third - 14*second + 7*first + 4*(square_sum - even_sum)


if __name__ == "__main__":
    print(solve([6, 3, 2, 1, 1, 1, 1, 1]))

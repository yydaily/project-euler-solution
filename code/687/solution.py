from fractions import Fraction
from math import comb, factorial


def solve():
    prime = {2, 3, 5, 7, 11, 13}
    poly = [1]
    answer = Fraction()
    for k in range(14):
        moment = comb(13, k)*sum(Fraction(x*factorial(52-j), factorial(52))
                                for j, x in enumerate(poly))
        weight = sum((-1)**(k-b)*comb(k, b)
                     for b in range(k+1) if 13-b in prime)
        answer += weight*moment
        new = [0]*(len(poly)+3)
        for j, x in enumerate(poly):
            new[j+1] += 12*x
            new[j+2] -= 36*x
            new[j+3] += 24*x
        poly = new
    return answer


if __name__ == "__main__":
    print(f"{float(solve()):.10f}")

from math import floor, log, pi, sqrt


def solve(n):
    h = log((1+sqrt(5))/2)
    # Logarithm of the integral, with the leading Stirling approximation.
    value = (n+0.5)*log(n)-n+0.5*log(2*pi)-(n+1)*log(h)
    error = 2*h/sqrt(2*pi*n)
    # The lower bound also pays for rounding each column down.
    low = 4+(value+log(1-2*error))/h
    high = 4+(value+1/(12*n)+log(1+error))/h
    assert floor(low) == floor(high)
    return floor(low)


if __name__ == "__main__":
    print(solve(1234567))

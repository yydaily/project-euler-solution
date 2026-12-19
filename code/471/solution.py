from math import log


def squares(n):
    return n*(n+1)*(2*n+1)//6


def solve(n):
    m = (n+1)//2
    if n < 10000:
        h = sum(1/k for k in range(m+1, n+1))
    else:
        # Difference H(n)-H(m), with error O(m^-4).
        h = log(n/m)+(1/n-1/m)/2+(1/m**2-1/n**2)/12
    linear = (n-m)*(n+m+1)//2
    return ((squares(m)-m)/6 + 5*(squares(n)-squares(m))/6
            - (2*n+1)*linear + (9*n*(n+1)+1)*(n-m)/6 - squares(n)*h)


if __name__ == "__main__":
    print(f"{solve(10**11):.9e}".replace("e+", "e"))

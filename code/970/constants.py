from decimal import Decimal as D, getcontext


def trig(x):
    c, s = D(1), x
    u, v = c, s
    for k in range(1, 110):
        u *= -x*x / (2*k*(2*k-1))
        v *= -x*x / (2*k*(2*k+1))
        c += u
        s += v
    return c, s


def check(digits):
    getcontext().prec = digits
    x, y, tau = D(-2), D("7.5"), D("6.28")
    for _ in range(12):
        c, s = trig(tau)
        tau -= s/c
        c, s = trig(y)
        a, b = (-x).exp()*c, -(-x).exp()*s
        u, v = x-1+a, y+b
        norm = (1-a)**2+b*b
        x -= (u*(1-a)-v*b)/norm
        y -= (v*(1-a)+u*b)/norm
    n, log = 10**6, D(10).ln()
    k = int(-n*x/log)-1
    m = round(n*y/tau)
    c, s = trig(n*y-m*tau)
    fraction = D(2)/3 + 2*(n*x+k*log).exp()*(c*x+s*y)/(x*x+y*y)
    for number in (-x, y, log, tau):
        print(divmod(round(number*10**24), 10**12))
    print(k, m, fraction)
    return str(fraction)[2:].replace('6', '')[:8]


if __name__ == "__main__":
    print(check(55), check(88))

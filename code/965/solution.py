from decimal import Decimal, localcontext


def solve(n):
    mu = [0]*(n+1)
    mu[1] = 1
    with localcontext() as ctx:
        ctx.prec = 40
        total = Decimal(0)
        for d in range(1, n+1):
            if not mu[d]:
                continue
            for j in range(2*d, n+1, d):
                mu[j] -= mu[d]
            m = n//d
            tail = subtotal = Decimal(0)
            for j in range(1, m+1):
                tail += Decimal(1)/(m+1-j)
                subtotal += tail/(j*j)
            total += mu[d]*subtotal/d**3
        return total/2


if __name__ == "__main__":
    print(f"{solve(10000):.13f}")

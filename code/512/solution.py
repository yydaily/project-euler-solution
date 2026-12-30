def solve(n):
    if n < 3:
        return (n+1)//2

    # small[j] starts at 2*j-1 and ends as the sum over the first j odd numbers.
    limit = int(n**(2/3))
    small = [0] + list(range(1, limit+1, 2))
    for p in range(3, limit+1, 2):
        if small[(p+1)//2] != p:
            continue
        for j in range((p+1)//2, len(small), p):
            small[j] -= small[j]//p
    for j in range(1, len(small)):
        small[j] += small[j-1]

    # large[i] = G(n//i). Only odd i are reached from i=1.
    last = n//(limit+1)
    large = [0]*(last+1)
    for i in range(last if last%2 else last-1, 0, -2):
        x = n//i
        total = ((x+1)//2)**2
        d = 3
        while d <= x:
            q = x//d
            count = (x//q-d)//2+1
            subtotal = small[(q+1)//2] if q <= limit else large[i*d]
            total -= count*subtotal
            d += 2*count
        large[i] = total
    return large[1]


if __name__ == "__main__":
    print(solve(5*10**8))

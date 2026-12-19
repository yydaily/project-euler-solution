def solve(n):
    top = 1 << (n.bit_length()-1)
    # All shorter blocks together contribute 1+4+...+(top/2)^2.
    count = n-top+1
    total = (top*top-1)//3 + count
    bit = 1
    while bit < top:
        cycles, tail = divmod(count, 2*bit)
        ones = cycles*bit + max(0, tail-bit)
        total += ones*(top//bit)
        bit *= 2
    return total % 10**9


if __name__ == "__main__":
    print(f"{solve(3**37):09d}")

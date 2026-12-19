from math import factorial


def lengths(n, base, step):
    result = []
    while n:
        x, count = n, 0
        while x:
            x //= step
            count += 1
        result.append(count)
        n //= base
    return result


def count(n):
    rows = lengths(n, 2, 3)
    cols = lengths(n, 3, 2)
    hooks = 1
    for i, width in enumerate(rows):
        for j in range(width):
            hooks *= width-j+cols[j]-i-1
    return factorial(sum(rows)) // hooks


def scientific(value):
    digits = str(value)
    leading = str(int(digits[:11]) + (digits[11:12] >= "5"))
    exponent = len(digits)-1 + (len(leading) > 11)
    return f"{leading[0]}.{leading[1:11]:0<10}e{exponent}"


if __name__ == "__main__":
    print(scientific(count(10**18)))

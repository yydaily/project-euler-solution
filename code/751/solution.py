def solve():
    prefix, scale = 2, 1
    a, slope, offset = 2, 1, 0
    while scale < 10**25:
        slope *= a
        offset = a * (offset + 1 - a)
        options = []
        for k in range(a, 2*a):
            base = 10**len(str(k))
            value, den = prefix * base + k, scale * base
            low = slope * value + offset * den
            if low < (k+1)*den and low + slope > k*den:
                options.append((k, value, den))
        assert len(options) == 1
        a, prefix, scale = options[0]
    unit = scale // 10**24
    rounded = (prefix + unit//2) // unit
    return str(rounded)[0] + "." + str(rounded)[1:]


if __name__ == "__main__":
    print(solve())

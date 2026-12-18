def factors(p, q, digits):
    modulus = p**digits
    s = 290797
    result = weight = tail = 0
    for i in range(1, q + 1):
        s = s * s % 50515093
        if i < digits:
            weight = weight * p + 1
            result += s % p * weight
        else:
            tail += s % p
    # From index 'digits' onward every coefficient is the same modulo p^digits.
    return (result + tail * ((modulus - 1) // (p - 1))) % modulus


if __name__ == "__main__":
    print(factors(61, 10**7, 10))

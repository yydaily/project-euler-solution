def terms_up_to_digits(digits):
    limit = 10**digits
    terms = []
    for base in range(2, 9 * digits + 1):
        power = base * base
        while power < limit:
            if power >= 10 and sum(map(int, str(power))) == base:
                terms.append(power)
            power *= base
    return sorted(terms)


if __name__ == "__main__":
    terms = terms_up_to_digits(18)
    print(terms[29])

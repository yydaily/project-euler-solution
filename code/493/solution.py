from math import comb


if __name__ == "__main__":
    # For any fixed colour, all twenty draws must miss its ten balls.
    absent = comb(60, 20)/comb(70, 20)
    print(f"{7*(1-absent):.9f}")

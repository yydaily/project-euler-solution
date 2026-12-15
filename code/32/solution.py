products = set()

# A four-digit product leaves five digits for the factors: 1 + 4 or 2 + 3.
for a in range(2, 100):
    first_b = 1000 if a < 10 else 100
    for b in range(first_b, 9999 // a + 1):
        product = a * b
        if "".join(sorted(f"{a}{b}{product}")) == "123456789":
            products.add(product)

print(sum(products))

# At index k the pair is (F[2k], F[2k+1]).
a, b = 1, 2
for k in range(1, 15):
    a, b = a + b, a + 2 * b
print(a * b)

from math import e

# Integrating the two regions split by x = 1/2 gives this closed form.
probability = (1 + e * (14 - 5 * e)) / 4
print(f"{probability:.10f}")

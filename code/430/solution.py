n, m = 10**10, 4000
delta = (2 - 1/n) / n
# The midpoint and truncation errors together are below 0.000001.
integral = (1 / (2*m + 1) - m * delta / (2*m - 1)
            + m * (m-1) * delta**2 / (2 * (2*m - 3)))
expected = n/2 + n/2 * integral
print(f"{expected:.2f}")

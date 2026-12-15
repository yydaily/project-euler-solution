side = 1001
layers = (side - 1) // 2

# The four corners of layer k sum to 4(2k + 1)^2 - 12k = 16k^2 + 4k + 4.
sum_k = layers * (layers + 1) // 2
sum_squares = layers * (layers + 1) * (2 * layers + 1) // 6
print(1 + 16 * sum_squares + 4 * sum_k + 4 * layers)

sum_of_even = 0
# Every third Fibonacci number is even: F(n+6) = 4*F(n+3) + F(n).
previous, even = 0, 2
while even <= 4000000:
    sum_of_even += even
    previous, even = even, 4 * even + previous
print(sum_of_even)

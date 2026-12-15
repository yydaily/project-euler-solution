#include <iostream>

int digitAt(int position) {
    int offset = position - 1;
    int first = 1, width = 1;

    // Each block contains 9 * first integers of the same width.
    while (offset >= 9 * first * width) {
        offset -= 9 * first * width;
        first *= 10;
        ++width;
    }

    // The quotient selects the integer, the remainder its digit from the left.
    int number = first + offset / width;
    int trailing = width - 1 - offset % width;
    for (int i = 0; i < trailing; ++i)
        number /= 10;
    return number % 10;
}

int main() {
    int product = 1;
    for (int position = 1; position <= 1'000'000; position *= 10)
        product *= digitAt(position);
    std::cout << product << '\n';
}

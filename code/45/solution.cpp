#include <iostream>

int main() {
    // H(h) = T(2h - 1). For P(p) = H(h), x = 6p - 1 and y = 4h - 1
    // satisfy x^2 - 3y^2 = -2. Start at the given match, 40755.
    long long x = 6 * 165 - 1;
    long long y = 4 * 143 - 1;
    do {
        // Multiplication by 2 + sqrt(3) generates consecutive solutions.
        long long next_x = 2 * x + 3 * y;
        y = x + 2 * y;
        x = next_x;
    } while (x % 6 != 5 || y % 4 != 3);

    long long h = (y + 1) / 4;
    std::cout << h * (2 * h - 1) << '\n';
}

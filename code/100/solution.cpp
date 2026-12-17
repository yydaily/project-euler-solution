#include <iostream>

int main() {
    // Multiply (2*total - 1) + (2*blue - 1)*sqrt(2) by 3 + 2*sqrt(2).
    long long blue = 3, total = 4;
    while (total <= 1'000'000'000'000LL) {
        long long next_blue = 3 * blue + 2 * total - 2;
        total = 4 * blue + 3 * total - 3;
        blue = next_blue;
    }
    std::cout << blue << '\n';
}

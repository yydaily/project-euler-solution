#include <array>
#include <iostream>

std::array<int, 10> digitCounts(int n) {
    std::array<int, 10> counts{};
    while (n > 0) {
        ++counts[n % 10];
        n /= 10;
    }
    return counts;
}

bool hasPermutedMultiples(int x) {
    auto counts = digitCounts(x);
    for (int k = 2; k <= 6; ++k) {
        if (digitCounts(k * x) != counts)
            return false;
    }
    return true;
}

int main() {
    for (int lower = 1; ; lower *= 10) {
        // 6x must have as many digits as x.
        int upper = (10 * lower - 1) / 6;
        // x and 2x agree modulo 9, so 9 divides x. Each power of 10 is 1 mod 9.
        for (int x = lower + 8; x <= upper; x += 9) {
            if (hasPermutedMultiples(x)) {
                std::cout << x << '\n';
                return 0;
            }
        }
    }
}

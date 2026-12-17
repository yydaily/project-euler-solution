#include <iostream>

int main() {
    constexpr int rows = 1000000000;
    int place = 1;
    while (place <= rows / 7)
        place *= 7;

    // total covers smaller prefixes, weight tracks the equal prefix.
    long long total = 0, weight = 1;
    for (; place > 0; place /= 7) {
        int digit = rows / place % 7;
        total = total * 28 + weight * digit * (digit + 1) / 2;
        weight *= digit + 1;
    }
    std::cout << total << '\n';
}

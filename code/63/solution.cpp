#include <cmath>
#include <iostream>

int main() {
    int count = 0;
    for (int base = 1; base <= 9; ++base) {
        // base^n >= 10^(n-1) iff n * (1 - log10(base)) <= 1.
        count += static_cast<int>(1 / (1 - std::log10(base)));
    }
    std::cout << count << '\n';
}

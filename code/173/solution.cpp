#include <iostream>

int main() {
    // For thickness a and hole side h, the tile count is 4*a*(a+h).
    constexpr int bound = 1000000 / 4;
    int total = 0;
    for (int a = 1; a * (a + 1) <= bound; ++a) {
        total += bound / a - a;
    }
    std::cout << total << '\n';
}

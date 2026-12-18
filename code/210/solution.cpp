#include <iostream>

int main() {
    constexpr long long r = 1'000'000'000;
    constexpr long long h = r / 8;
    constexpr long long limit = 2 * h * h - 1;
    // The largest allowed y decreases as x increases.
    long long y = 2 * h;
    while (y * y > limit) --y;
    long long disk = 1 + 4 * y + 4 * (h - 1);  // Center, axes and diagonals.
    for (long long x = 1; x < h; ++x) {
        while (x * x + y * y > limit) --y;
        disk += 8 * (y - x);
    }

    long long atO = r * r;
    long long atC = r * r / 2;
    long long atB = disk - (2 * h - 1);  // Exclude the open segment OC.
    std::cout << atO + atC + atB << '\n';
}

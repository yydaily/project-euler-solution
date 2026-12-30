#include <iostream>

int main() {
    constexpr long long r = 1'000'000'000;
    constexpr long long h = r / 8;
    constexpr long long limit = 2 * h * h - 1;
    // Scan from the diagonal to the axis. The upper bound rises by at most one.
    long long y = h, octant = 0;
    for (long long x = h - 1; x >= 0; --x) {
        if (x * x + (y + 1) * (y + 1) <= limit) ++y;
        if (x > 0) octant += y - x;
    }
    long long disk = 8 * octant + 4 * y + 4 * (h - 1) + 1;

    long long atO = r * r;
    long long atC = r * r / 2;
    long long atB = disk - (2 * h - 1);  // Exclude the open segment OC.
    std::cout << atO + atC + atB << '\n';
}

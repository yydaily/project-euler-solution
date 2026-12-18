#include <cmath>
#include <iomanip>
#include <iostream>

double expectation(int players) {
    int half = players / 2;
    // The bounded root of r^2 + 10r + 1 = 0 gives the boundary correction.
    double power = std::pow(-1 / (5 + std::sqrt(24)), half);
    double correction = 3 * players / std::sqrt(96) * (1 - power) / (1 + power);
    return 1.5 * half * half + correction;
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << expectation(100) << '\n';
}

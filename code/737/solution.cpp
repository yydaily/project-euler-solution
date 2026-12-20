#include <iostream>
#include <vector>
#include <cmath>

int solve(int loops) {
    const double pi = std::acos(-1.0), target = 2 * pi * loops;
    double h = 0, angle = 0, hError = 0, angleError = 0;
    for (int i = 1; ; ++i) {
        double term = 1.0 / i - hError;
        double updated = h + term;
        hError = (updated - h) - term;
        h = updated;
        if (angle + pi / 2 > target && angle + std::acos(std::sqrt(h / i) / 2) > target)
            return i + 1;

        double z = (1 - h / (4.0 * i)) / ((i + 1) * h + 1);
        double x = std::sqrt(z);
        double delta = i < 100000 ? std::asin(x) : x * (1 + z * (1.0 / 6 + z * 3 / 40));
        term = delta - angleError;
        updated = angle + term;
        angleError = (updated - angle) - term;
        angle = updated;
    }
}

int main() {
    std::cout << solve(2020) << '\n';
}

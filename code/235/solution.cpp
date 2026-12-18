#include <cmath>
#include <iomanip>
#include <iostream>

double solve() {
    double low = 1.001, high = 1.003;
    for (int i = 0; i < 45; ++i) {
        double r = (low + high) / 2;
        double x = r - 1;
        // (s(5000) + 6*10^11) * (r - 1)^2
        double value = 6e11 * x * x - 3 - 900 * x + (3 - 14100 * x) * std::pow(r, 5000);
        if (value > 0) low = r;
        else high = r;
    }
    return (low + high) / 2;
}

int main() {
    std::cout << std::fixed << std::setprecision(12) << solve() << '\n';
}

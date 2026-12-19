#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>
#include <stdexcept>

double balance(double t) {
    // Scaled difference, with expm1 preserving small terms.
    double value = -std::expm1(-15*t)/t;
    double u = t;
    for (int i = 0; i < 100; i++) {
        value += std::expm1(-u)/(2*u);
        u *= 2;
    }
    return value;
}

double solve() {
    double lo = 1e-9, hi = 4e-9;
    for (int i = 0; i < 40; i++) {
        double mid = (lo+hi)/2;
        if (balance(mid) < 0) lo = mid;
        else hi = mid;
    }
    // Widen the bracket and check the signs away from rounding noise.
    lo -= 1e-18;
    hi += 1e-18;
    if (!(balance(lo) < -1e-11 && balance(hi) > 1e-11))
        throw std::runtime_error("uncertain root bracket");
    double lower = -std::expm1(-lo*(1e9-14));
    double upper = -std::expm1(-hi*(1e9-1));
    if (std::round(lower*1e7) != std::round(upper*1e7))
        throw std::runtime_error("ruin bounds too wide");
    return lower;
}

int main() {
    std::cout << std::fixed << std::setprecision(7) << solve() << '\n';
}

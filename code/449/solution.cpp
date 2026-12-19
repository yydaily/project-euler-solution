#include <cmath>
#include <iomanip>
#include <iostream>

// Volume of a unit-thick coating for a >= b > 0.
double chocolate(double a, double b) {
    double pi = std::acos(-1.0);
    if (a == b) return 4 * pi * (a * a + a + 1.0 / 3);
    double c = std::sqrt(a * a - b * b);
    double area = a * a + a * b * b / c * std::log((a + c) / b);
    double curvature = b + a * a / c * std::atan(c / b);
    return 2 * pi * (area + curvature + 2.0 / 3);
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << chocolate(3, 1) << '\n';
}

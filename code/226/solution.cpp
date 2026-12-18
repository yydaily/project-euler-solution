#include <algorithm>
#include <cmath>
#include <iomanip>
#include <iostream>

double radius(double x) {
    return std::sqrt(x * (0.5 - x));
}

// Integral of the circle's vertical half-height from 1/4 to x.
double arc(double x) {
    return (x - 0.25) * radius(x) / 2 + std::asin(4 * x - 1) / 32;
}

double area(double a, double b, double left, double right) {
    double width = b - a;
    double low = std::min(radius(a), radius(b));
    double high = std::max(radius(a), radius(b));
    double bottom = std::min(left, right);
    double top = std::max(left, right) + width;
    if (top <= 0.5 - high) return 0;
    if (bottom >= 0.5 + high) return 2 * (arc(b) - arc(a));
    if (bottom >= 0.5 - low && top <= 0.5 + low) {
        // The curve is a chord plus a scaled copy of the entire curve.
        return width * (left + right + width - 1) / 2 + arc(b) - arc(a);
    }
    if (width <= 0x1p-36) return 0;
    double mid = (a + b) / 2;
    double height = (left + right + width) / 2;
    return area(a, mid, left, height) + area(mid, b, height, right);
}

int main() {
    double result = area(0, 0.25, 0, 0.5) + area(0.25, 0.5, 0.5, 0.5);
    std::cout << std::fixed << std::setprecision(8) << result << '\n';
}

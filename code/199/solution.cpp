#include <cmath>
#include <iomanip>
#include <iostream>

double fill(double a, double b, double c, double opposite, int depth) {
    // The two curvatures tangent to a, b and c sum to 2*(a+b+c).
    double k = 2 * (a + b + c) - opposite;
    double area = 1 / (k * k);
    if (depth == 1) return area;
    double first = fill(a, b, k, c, depth - 1);
    if (a == b && b == c) return area + 3 * first;
    double second = fill(a, c, k, b, depth - 1);
    if (a == b) return area + first + 2 * second;
    return area + first + second + fill(b, c, k, a, depth - 1);
}

int main() {
    double outer = 3 - 2 * std::sqrt(3.0);
    double centre = fill(1, 1, 1, outer, 10);
    double edge = fill(1, 1, outer, 1, 10);
    double uncovered = 1 - (3 + centre + 3 * edge) * outer * outer;
    std::cout << std::fixed << std::setprecision(8) << uncovered << '\n';
}

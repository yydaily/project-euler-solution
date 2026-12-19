#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double length(double a, double b) {
    const int steps = 512;
    double step = 2*std::acos(-1.0)/steps, total = 0;
    for (int i = 0; i < steps; i++) {
        double t = step*i;
        double c = std::cos(t), s = std::sin(t);
        double radius = std::sqrt(a*a*c*c+b*b*s*s);
        total += a*b*radius/(a*a*s*s+b*b*c*c);
    }
    return step*total;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << length(1, 4)+length(3, 4) << '\n';
}

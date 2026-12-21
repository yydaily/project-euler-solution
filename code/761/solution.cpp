#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double speed(int n) {
    double a = std::acos(-1.0) / n;
    double t = std::tan(a);
    int k = 1;
    while (std::sin((k+1)*a) < (n+k+1)*t*std::cos((k+1)*a)) ++k;
    double b = (n+k)*t;
    double c = 1 - b/std::tan(k*a);
    double u = (b + std::sqrt(b*b - 4*c)) / 2;
    return std::sqrt(1 + u*u);
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << speed(6) << '\n';
}

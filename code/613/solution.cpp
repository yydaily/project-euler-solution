#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double probability(double a, double b) {
    double c = std::hypot(a, b);
    double pi = std::acos(-1.0);
    double meanA = (a/b)*std::log(c/a);
    double meanB = (b/a)*std::log(c/b);
    return (pi - meanA - meanB)/(2*pi);
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << probability(30, 40) << '\n';
}

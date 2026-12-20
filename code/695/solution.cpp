#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double solve() {
    // Conditional medians after normalizing both coordinate ranges.
    double same = 5.0/12;
    double r = (3-std::sqrt(5.0))/2;
    double extra = 0.25-11*r/12-std::log(1-r)-std::log(2.0)/2;
    double different = 1.0/3+2*extra;
    return (same+2*different)/12;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve() << '\n';
}

#include <iostream>
#include <iomanip>
#include <cmath>

double length(int n) {
    const double r = 0.999;
    double c = 1/std::tan(std::acos(-1.0)/n);
    double v = r/std::sqrt(1+c*c-r*r);
    return std::atan(v) + c*std::atanh(c*v);
}

double solve() {
    int lo = 2, hi = 4;
    while (length(hi) <= 1000) hi *= 2;
    while (hi-lo > 1) {
        int mid = (lo+hi)/2;
        if (length(mid) > 1000) hi = mid;
        else lo = mid;
    }
    return hi*length(hi);
}

int main() {
    std::cout << std::fixed << std::setprecision(2) << solve() << '\n';
}

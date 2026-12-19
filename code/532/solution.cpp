#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double length(int n) {
    const int steps = 4096;
    double h = std::asin(0.999)/steps;
    double ratio = 1/std::tan(std::acos(-1.0)/n);
    double sum = 0;
    for (int i = 0; i <= steps; ++i) {
        int weight = i == 0 || i == steps ? 1 : (i%2 == 0 ? 2 : 4);
        double t = ratio/std::cos(i*h);
        sum += weight*std::sqrt(1+t*t);
    }
    return sum*h/3;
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

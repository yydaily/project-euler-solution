#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double solve() {
    double target = 50*std::sqrt(2);
    double lo = 0, hi = 0.1;
    for (int step = 0; step < 60; ++step) {
        double mid = (lo+hi)/2, offset = 0;
        for (int v = 5; v <= 10; ++v) {
            double width = v == 10 ? target-50 : 10;
            double s = v*mid;
            offset += width*s/std::sqrt(1-s*s);
        }
        if (offset < target) lo = mid;
        else hi = mid;
    }
    double days = 0;
    for (int v = 5; v <= 10; ++v) {
        double width = v == 10 ? target-50 : 10;
        double s = v*lo;
        days += width/(v*std::sqrt(1-s*s));
    }
    return days;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve() << '\n';
}

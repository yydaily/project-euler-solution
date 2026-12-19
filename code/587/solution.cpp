#include <iostream>
#include <vector>
#include <cmath>

double ratio(int n) {
    double y = 1/(n+1+std::sqrt(2.0*n));
    double t = 1-n*y;
    return (y+t-std::asin(t))/(2-std::acos(-1.0)/2);
}

int solve(double target) {
    int lo = 0, hi = 1;
    while (ratio(hi) >= target) hi *= 2;
    while (hi-lo > 1) {
        int mid = lo+(hi-lo)/2;
        if (ratio(mid) < target) hi = mid;
        else lo = mid;
    }
    return hi;
}

int main() {
    std::cout << solve(0.001) << '\n';
}

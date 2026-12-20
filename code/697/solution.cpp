#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double probability(int n, double x) {
    // Poisson weights relative to the term at n-1.
    double left = 1, right = 0, weight = 1;
    for (int k = n-1; k > 0 && weight >= 1e-18; --k) {
        weight *= k/x;
        left += weight;
    }
    weight = 1;
    for (int k = n; weight >= 1e-18; ++k) {
        weight *= x/k;
        right += weight;
    }
    return left/(left+right);
}

double solve(int n) {
    double lo = n, hi = n+2*std::sqrt(n);
    for (int i = 0; i < 50; ++i) {
        double mid = (lo+hi)/2;
        if (probability(n, mid) > 0.25) lo = mid;
        else hi = mid;
    }
    return (lo+hi)/(2*std::log(10.0));
}

int main() {
    std::cout << std::fixed << std::setprecision(2) << solve(10000000) << '\n';
}

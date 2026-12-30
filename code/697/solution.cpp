#include <iostream>
#include <utility>
#include <iomanip>
#include <cmath>

std::pair<double, double> weights(int n, double x) {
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
    return {left, right};
}

double probability(int n, double x) {
    auto [left, right] = weights(n, x);
    return left/(left+right);
}

double solve(int n) {
    double x = n;
    for (int i = 0; i < 12; ++i) {
        auto [left, right] = weights(n, x);
        // The derivative is -1/(left+right).
        double step = (3*left-right)/4;
        x += step;
        if (std::abs(step) < 1e-9) break;
    }
    return x/std::log(10.0);
}

int main() {
    std::cout << std::fixed << std::setprecision(2) << solve(10000000) << '\n';
}

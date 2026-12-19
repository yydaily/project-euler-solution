#include <iostream>
#include <vector>
#include <iomanip>

double solve(int n) {
    double term = 1, total = 1;
    for (int j = 1; j < n; ++j) {
        term *= (n-j)/(double)n;
        total += term;
        if (n*term < 1e-12) break;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(1000000) << '\n';
}

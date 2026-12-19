#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double expected(double a, double b, double p) {
    double x = (1-p)*a, y = (1-p)*b;
    double d = std::sqrt(p*p+2*p*(x+y)+(x-y)*(x-y));
    return 2*a/(d*(p+(y-x)+d));
}

double solve(int n) {
    double total = 0;
    for (int k = 3; k <= n; ++k) {
        double a = 1/std::sqrt(k+3);
        total += expected(a, a+1.0/(k*k), 1.0/(k*k*k));
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(50) << '\n';
}

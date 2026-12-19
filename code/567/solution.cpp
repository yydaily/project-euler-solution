#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>
#include <algorithm>

double harmonic(int n) {
    if (n < 100) {
        double h = 0;
        for (int i = 1; i <= n; ++i) h += 1.0/i;
        return h;
    }
    double x = 1.0/n;
    return std::log(n) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120;
}

double solve(int m) {
    double end = 0, correction = 0;
    for (int i = std::max(1, m-63); i <= m; ++i)
        end = end/2 + (2 - std::ldexp(1.0, -i))/i;
    for (int i = 1; i <= 64 && i <= m; ++i)
        correction += std::ldexp(1.0, -i)/i;
    return 4*harmonic(m) - 2*correction - end;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(123456789) << '\n';
}

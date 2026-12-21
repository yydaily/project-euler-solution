#include <iostream>
#include <cmath>
#include <iomanip>
double solve(int n) {
    long long a = 0, b = 1, u = 0, v = 1;
    for (int i = 2; i <= n; ++i) {
        long long second = b+a, third = v+3*u;
        a = b;
        b = second;
        u = v;
        v = third;
    }
    double variance = b-1;
    return (v-3*b+2)/(variance*std::sqrt(variance));
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(50) << '\n';
}

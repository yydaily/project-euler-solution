#include <iostream>
#include <vector>
#include <cmath>

double expected(int n) {
    double h = 0, h2 = 0;
    if (n < 1000) {
        for (int i = 1; i <= n; ++i) {
            h += 1.0 / i;
            h2 += 1.0 / (i * i);
        }
    } else {
        double x = 1.0 / n, pi = std::acos(-1.0);
        h = std::log(n) + 0.5772156649015328606 + x/2 - x*x/12;
        h2 = pi*pi/6 - x + x*x/2 - x*x*x/6;
    }
    return n * (h*h + h2) / 2;
}

long long solve(int n) {
    return std::llround(expected(n));
}

int main() {
    std::cout << solve(100000000) << '\n';
}

#include <iostream>
#include <vector>
#include <cmath>

double harmonic(int n) {
    if (n < 100) {
        double h = 0;
        for (int i = 1; i <= n; ++i) h += 1.0/i;
        return h;
    }
    double x = 1.0/n;
    return std::log(n) + 0.57721566490153286 + x/2 - x*x/12 + x*x*x*x/120;
}

int leading(int n) {
    if (n <= 12) {
        long long num = 0, den = 1;
        for (int i = 1; i <= n; ++i) {
            num = num*i + den;
            den *= i;
        }
        den <<= n;
        while (num < 1000000*den) num *= 10;
        return (int)(num/den);
    }
    // Remove the large integer part before converting to floating point.
    double part = n*301029995L % 1000000000 / 1e9 + n*6.639811952137389e-10;
    double exponent = std::log10(harmonic(n)) - part;
    return (int)std::pow(10, 6 + exponent - std::floor(exponent));
}

int main() {
    std::cout << leading(123456789) << '\n';
}

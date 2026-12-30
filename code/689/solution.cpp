#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double solve(int terms, int digits) {
    double pi = std::acos(-1.0);
    double mean = pi*pi/12, ans = 0.75;
    double tail = digits+0.5;
    // Odd harmonics vanish, and multiples of four cancel at the endpoints.
    for (int k = 2; k <= terms; k += 4) {
        double t = pi*k;
        double product = 1;
        int i = 1;
        for (; i <= digits && i <= 128; ++i)
            product *= std::cos(t/(2.0*i*i));
        // No remaining factor can increase the magnitude.
        if (std::abs(product) < 1e-15) continue;
        for (; i <= digits; ++i)
            product *= std::cos(t/(2.0*i*i));
        product *= std::exp(-t*t/(24*tail*tail*tail));
        ans += (std::sin(t*(mean-0.5))-std::sin(t*mean))*product/t;
    }
    return ans;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(4096, 16384) << '\n';
}

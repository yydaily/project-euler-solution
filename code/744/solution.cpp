#include <iostream>
#include <vector>
#include <iomanip>

double solve(long long n, double p) {
    if (p > 0.5) p = 1 - p;
    double q = 1 - p, deficit = 0;
    if (4 * n * (0.5 - p) * (0.5 - p) < 40) {
        // Probability of the weaker side winning by one point.
        double prob = p;
        for (long long i = 1; i < n; ++i) prob *= 2 * p * q * (2 * i - 1) / i;
        for (long long j = n - 1; j >= 0; --j) {
            deficit += (n - j) * prob;
            if (j > 0) prob *= j / ((n + j - 1) * q);
        }
    }
    return (q * (2 * n + 1) - n + deficit) / (q * (2 * n + 1));
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(100000000000LL, 0.4999) << '\n';
}

#include <iostream>
#include <cmath>
#include <iomanip>
double logMean(int n) {
    if (n == 0) return log(192.0)/4;
    int t = 1;
    while (t <= n) t *= 2;
    double b = (double)(1LL << n), q = (double)(1LL << (t-n));
    double logProduct = log(q) + 3*log(q-1) + 3*log(b-1);
    if (q == 2) return (logProduct + log(2*(b-1))) / 10;
    return (logProduct + log(b-1) + log(q-2) - log(q-1)) / 12;
}

double solve() {
    double sum = 0;
    for (int n = 0; n <= 50; ++n) sum += logMean(n);
    return exp(sum/51);
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << solve() << '\n';
}

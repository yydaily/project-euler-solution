#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

double correction(double x) {
    double y = 1/x, z = y*y;
    return y/2-z/12+z*z/120-z*z*z/252;
}

double harmonic(long long n) {
    int m = n < 128 ? (int)n : 128;
    double total = 0;
    for (int i = 1; i <= m; i++) total += 1.0/i;
    return total+std::log((double)n/m)+correction(n)-correction(m);
}

double difference(long long n) {
    int depth = 0;
    for (long long x = n; x > 0; x >>= 1) ++depth;
    double balanced = (depth*(n+1)-(1LL << depth)+1)/(double)n;
    double randomised = 2*(n+1)*harmonic(n)/n-3;
    return randomised-balanced;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << difference(10000000000LL) << '\n';
}

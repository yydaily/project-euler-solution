#include <cmath>
#include <cstdio>

double emptyFraction(long long n) {
    // The combined tail and endpoint correction are below 1e-20 for n >= 32.
    if (n >= 32) return (1+std::exp(-2.0))/2;
    double term = 1, sum = 1;
    for (int k = 1; k <= n-3; k++) {
        term *= -2.0/k;
        sum += term;
    }
    return (1+sum)/2-term/n;
}

int main() {
    std::printf("%.14f\n", emptyFraction(1000000000000000000LL));
}

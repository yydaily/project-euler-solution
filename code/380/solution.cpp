#include <algorithm>
#include <cmath>
#include <iomanip>
#include <iostream>
using namespace std;

long double logTwiceSinh(long double x) {
    return x + log1p(-exp(-2*x));
}

long double logCount(int m, int n) {
    if (m > n) swap(m, n);
    const long double pi = acos(-1.0L);
    long double sum = 0;
    // Collapse the product over the longer side using a Chebyshev polynomial.
    for (int i = 1; i < m; ++i) {
        long double t = 2 * asinh(sin(pi*i/(2*m)));
        sum += logTwiceSinh(n*t) - logTwiceSinh(t);
    }
    return sum / log(10.0L);
}

int main() {
    long double power = logCount(100, 500);
    int exponent = floor(power);
    cout << fixed << setprecision(4) << pow(10.0L, power-exponent) << 'e' << exponent << '\n';
}

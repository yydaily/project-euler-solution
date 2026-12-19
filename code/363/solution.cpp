#include <cmath>
#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    constexpr int n = 1024;
    const long double pi = acos(-1.0L);
    const long double v = 2 - sqrt((22 - 5 * pi) / 3);
    // Both endpoints have speed 3v. Simpson weights alternate between 4 and 2.
    long double sum = 6 * v;
    for (int i = 1; i < n; ++i) {
        long double t = (long double)i / n, u = 1 - t;
        long double a = 2 * (1 - v) * t * u;
        sum += (i % 2 ? 4 : 2) * 3 * hypot(a + v*t*t, a + v*u*u);
    }
    long double length = sum / (3 * n);
    cout << fixed << setprecision(10) << 100 * (length - pi/2) / (pi/2) << '\n';
}

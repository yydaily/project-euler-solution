#include <cmath>
#include <iostream>
using namespace std;

int main() {
    constexpr int digits = 1000;
    const double sqrt5   = sqrt(5.0);
    const double phi     = (1 + sqrt5) / 2;

    // F(n) is the nearest integer to phi^n / sqrt(5). The smallest 1000-digit number is 10^999.
    const double index = (digits - 1 + log10(sqrt5)) / log10(phi);
    cout << static_cast<int>(ceil(index)) << '\n';
    return 0;
}

#include <iostream>

long long solve(long long n) {
    long long m = (n + 1) / 2;
    long long bit = 1;
    while (bit <= m / 2) bit *= 2;

    // (a[k], a[k+1]) for the binary prefix k processed so far.
    long long a = 1, b = 2;
    for (bit /= 2; bit; bit /= 2) {
        long long middle = a - 3 * b;
        if (m & bit) {
            a = middle;
            b *= 2;
        } else {
            a *= 2;
            b = middle;
        }
    }
    return 4 - (n % 2 ? 3 : 1) * a;
}

int main() {
    std::cout << solve(1000000000000) << '\n';
}

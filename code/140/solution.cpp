#include <iostream>

int main() {
    // The two sequences alternate, with denominators b^2 - ab - a^2 of 11 and 1.
    long long a = 2, b = 5, c = 1, d = 2;
    long long total = 0;
    for (int pair = 0; pair < 15; ++pair) {
        total += a * (b + 3 * a) / 11;
        total += c * (d + 3 * c);
        a += b;
        b += a;
        c += d;
        d += c;
    }
    std::cout << total << '\n';
}

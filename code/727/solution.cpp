#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


double distance(double a, double b, double c) {
    double product = a * b * c;
    double h = product * (a + b + c);
    double u = a * b + b * c + c * a;
    double radius = product / (u + 2 * std::sqrt(h));
    return radius * std::sqrt((u * u - 3 * h) / h);
}

double solve(int limit) {
    double total = 0;
    int count = 0;
    for (int a = 1; a < limit - 1; ++a) {
        for (int b = a + 1; b < limit; ++b) {
            long long g = gcd(a, b);
            for (int c = b + 1; c <= limit; ++c) {
                if (gcd(g, c) != 1) continue;
                total += distance(a, b, c);
                ++count;
            }
        }
    }
    return total / count;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(100) << '\n';
}

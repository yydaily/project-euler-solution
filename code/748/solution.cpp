#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cstdlib>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long solve(long long n) {
    long long total = 0;
    for (long long u = 1; 2*u*u*u*u <= n; ++u) {
        for (long long v = 1 - u % 2; v < u; v += 2) {
            long long c = u*u + v*v;
            if (2*c*c > n) break;
            if (gcd(u, v) != 1) continue;
            long long real = u*u - v*v, imag = 2*u*v;
            for (int sign = 1; sign >= -1; sign -= 2) {
                if (v == 0 && sign < 0) continue;
                long long x = std::abs(2*real - sign*3*imag);
                long long y = std::abs(2*imag + sign*3*real);
                if (x % 13 == 0 && y % 13 == 0) continue;
                long long a = std::min(x, y), b = std::max(x, y);
                if (b * std::max(a, c) <= n)
                    total = (total + (a+b)*c + a*b) % 1000000000;
            }
        }
    }
    return total;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(10000000000000000LL) << '\n';
}

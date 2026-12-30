#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cstdlib>

long long solve(long long n) {
    long long total = 0;
    for (long long u = 1; 3*u*u*u*u <= n; ++u) {
        int first = 1 - (int)(u % 2), t = (int)u;
        std::vector<char> bad(t);
        while (t % 2 == 0) t /= 2;
        for (int p = 3; t > 1; p += 2) {
            if (p*p > t) p = t;
            if (t % p != 0) continue;
            for (int v = first*p; v < u; v += 2*p) bad[v] = true;
            while (t % p == 0) t /= p;
        }
        for (long long v = first; v < u; v += 2) {
            long long c = u*u + v*v;
            if (3*c*c > n) break;
            if (bad[(int)v]) continue;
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

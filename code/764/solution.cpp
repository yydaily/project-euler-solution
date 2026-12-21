#include <iostream>
#include <vector>
#include <iomanip>
#include <cstdlib>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a % b;
        a = b;
        b = r;
    }
    return a;
}

long long fourth(long long x) {
    return x*x*x*x;
}

long long solve(long long n) {
    long long total = 0;
    for (long long a = 1; fourth(a) <= n; a += 2) {
        long long u = fourth(a);
        for (long long b = a+2; u+fourth(b) <= 2*n; b += 2) {
            if (gcd(a,b) != 1) continue;
            long long v = fourth(b);
            total = (total + (v-u)/8 + a*b + (u+v)/2) % 1000000000;
        }
        for (long long b = 1; 4*(u+4*fourth(b)) <= n; ++b) {
            if (gcd(a,b) != 1) continue;
            long long v = 4*fourth(b);
            total = (total + std::abs(u-v) + 4*a*b + 4*(u+v)) % 1000000000;
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000000000000LL) << '\n';
}

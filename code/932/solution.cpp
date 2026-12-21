#include <iostream>
#include <numeric>
long long inverse(long long a, long long b) {
    if (a == 1) return 1;
    return (1 - b * inverse(b % a, a)) / a;
}

long long solve(int digits) {
    long long limit = 1, total = 0, base = 1;
    for (int i = 0; i < digits; ++i) limit *= 10;
    for (int d = 1; d <= (digits+1)/2; ++d) {
        base *= 10;
        long long m = base-1;
        for (long long v = 1; v*v <= m; ++v) {
            if (m%v != 0 || std::gcd(v, m/v) != 1) continue;
            for (int side = 0; side < 2; ++side) {
                long long a = side == 0 ? v : m/v, b = m/a;
                long long x = b == 1 ? m : a*((inverse(a%b, b)+b)%b);
                long long square = x*x;
                if (square >= base && square < limit && square%base >= base/10)
                    total += square;
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(16) << '\n';
}

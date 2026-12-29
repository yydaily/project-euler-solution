#include <cmath>
#include <iostream>
#include <numeric>
#include <set>

long long squarefree_part(long long n) {
    for (long long d = 2; d * d <= n; ++d)
        while (n % (d * d) == 0)
            n /= d * d;
    return n;
}

int main() {
    constexpr long long limit = 1000000000000LL;
    std::set<long long> squares;
    for (long long b = 1; ; ++b) {
        long long min_cube = (b + 1) * (b + 1) * (b + 1);
        if (min_cube * b + b * b >= limit)
            break;
        long long required = squarefree_part(b);
        for (long long s = 1; s <= b; ++s) {
            // The squarefree part of c must divide b, and vice versa.
            if (b % s != 0 || squarefree_part(s) != s)
                continue;
            for (long long t = 1; ; ++t) {
                long long c = s * t * t;
                long long leading = b * c * c, offset = b * b * c;
                if (min_cube * leading + offset >= limit)
                    break;
                if (c % required != 0)
                    continue;
                for (long long a = b + 1; ; ++a) {
                    long long n = a * a * a * leading + offset;
                    if (n >= limit)
                        break;
                    long long root = std::sqrt(n);
                    if (root * root == n && std::gcd(a, b) == 1)
                        squares.insert(n);
                }
            }
        }
    }
    std::cout << std::accumulate(squares.begin(), squares.end(), 0LL) << '\n';
}

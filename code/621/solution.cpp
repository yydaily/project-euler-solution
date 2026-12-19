#include <iostream>
#include <vector>
#include <cmath>

long long triples(long long n) {
    long long total = 0;
    for (long long x = 1; 3*x*x <= n; x += 2) {
        long long remaining = n-x*x;
        long long z = (long long)std::sqrt(remaining-x*x) | 1;
        for (long long y = x; y <= z; y += 2) {
            long long target = remaining-y*y;
            while (z >= y && z*z > target) z -= 2;
            if (z < y) break;
            if (z*z == target)
                total += x == z ? 1 : (x == y || y == z ? 3 : 6);
        }
    }
    return total;
}

long long solve(long long n) {
    long long m = 8*n+3;
    int k = 0;
    while (m%9 == 0) {
        m /= 9;
        ++k;
    }
    long long count = triples(m);
    // Lift solutions with at least one coordinate prime to 3.
    long long primitive = count * (m%3 == 0 ? 3 : (m%3 == 1 ? 4 : 2));
    for (int i = 0; i < k; ++i) {
        count += primitive;
        primitive *= 3;
    }
    return count;
}

int main() {
    std::cout << solve(17526000000000LL) << '\n';
}

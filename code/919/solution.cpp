#include <iostream>
#include <numeric>
long long solve(long long limit) {
    long long total = 0;
    for (int s = -1; s <= 1; s += 2) {
        for (long long q = 1; q*q <= 8*limit; ++q) {
            // 4p + sq > 0 and c <= b.
            for (long long p = (s == 1 ? -(q-1)/4 : q/4+1);
                 2*(p+q)*(p+q) <= (4-s)*q*q; ++p) {
                long long b = 2*(q*q - p*p);
                long long c = q*(4*p + s*q);
                long long a = b + p*(4*p + s*q);
                if (std::gcd(p, q) != 1) continue;
                long long per = (a+b+c) / std::gcd(a, std::gcd(b, c));
                long long k = limit / per;
                total += per*k*(k+1)/2;
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}

#include <iostream>
#include <numeric>
long long solve(long long limit) {
    long long total = 0;
    const long long divisors[] = {1, 3, 5, 15};
    for (int s = -1; s <= 1; s += 2) {
        for (long long q = 1; q*q <= 8*limit; ++q) {
            long long start = s == 1 ? -(q-1)/4 : q/4+1;
            long long factor = q%2 == 0 ? 2 : 1, step = (4+s)*q;
            for (long long divisor : divisors) {
                if (std::gcd(q, divisor) != 1) continue;
                long long g = factor*divisor, last = g*limit/step-q;
                // 4 is its own inverse modulo every divisor of 15.
                long long first = start + ((-4*s*q-start)%divisor + divisor)%divisor;
                if (factor == 2 && first%2 == 0) first += divisor;
                for (long long p = first; p <= last && 2*(p+q)*(p+q) <= (4-s)*q*q; p += g) {
                    if (std::gcd(4*p+s*q, 15) != divisor || std::gcd(p, q) != 1) continue;
                    long long per = step*(q+p)/g;
                    long long k = limit/per;
                    total += per*k*(k+1)/2;
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
